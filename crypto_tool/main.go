package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/etl-madness/flowcore/flowcrypto"
)

//go:embed product_version.json
var productVersionJSON []byte

type productMetadata struct {
	Version     string `json:"version"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

var currentProductMetadata = loadProductMetadata()

func loadProductMetadata() productMetadata {
	var metadata productMetadata
	if err := json.Unmarshal(productVersionJSON, &metadata); err != nil {
		panic(fmt.Errorf("parse embedded product_version.json: %w", err))
	}

	metadata.Version = strings.TrimSpace(metadata.Version)
	metadata.Version = strings.TrimPrefix(strings.TrimPrefix(metadata.Version, "v"), "V")
	metadata.Title = strings.TrimSpace(metadata.Title)
	metadata.Description = strings.TrimSpace(metadata.Description)
	if metadata.Version == "" {
		panic("product_version.json: version is required")
	}
	if metadata.Title == "" {
		panic("product_version.json: title is required")
	}
	if metadata.Description == "" {
		panic("product_version.json: description is required")
	}

	return metadata
}
func resolveSecureKey(cliKey string) string {
	return resolveSecureKeyWithFile(cliKey, "")
}

func resolveSecureKeyWithFile(cliKey, keyFilePath string) string {
	if strings.TrimSpace(cliKey) != "" {
		return strings.TrimSpace(cliKey)
	}
	if strings.TrimSpace(keyFilePath) != "" {
		data, err := os.ReadFile(strings.TrimSpace(keyFilePath))
		if err == nil {
			return strings.TrimSpace(string(data))
		}
		fmt.Fprintf(os.Stderr, "[WARNING] Failed reading key file %s: %v\n", keyFilePath, err)
	}
	if envKey := strings.TrimSpace(os.Getenv("FLOW_SECURE_KEY")); envKey != "" {
		return envKey
	}
	if envKey := strings.TrimSpace(os.Getenv("SECURE_KEY")); envKey != "" {
		return envKey
	}
	return ""
}

func readInput(inputPath string) ([]byte, error) {
	if inputPath == "" || inputPath == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(inputPath) // #nosec G304 -- CLI-specified input file path
}

func writeOutput(outputPath string, data []byte) error {
	if outputPath == "" || outputPath == "-" {
		_, err := os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(outputPath, data, 0600) // #nosec G703 -- CLI-specified output file path
}

func writeSecretOutput(outputPath string, data []byte) error {
	if outputPath == "" || outputPath == "-" {
		_, err := os.Stdout.Write(data)
		return err
	}

	file, err := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE, 0600) // #nosec G304 -- CLI-specified secret output file path
	if err != nil {
		return err
	}
	if err := file.Chmod(0600); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Truncate(0); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func signatureOutput(format string, sigBytes, content []byte, wrap, binary bool) []byte {
	if wrap {
		return []byte(flowcrypto.WrapSignedPayload(format, sigBytes, content))
	}
	if binary || format == "PGP" || format == "OPENPGP" || format == "PKCS7" {
		return sigBytes
	}
	return []byte(flowcrypto.WrapSignatureOnly(format, sigBytes) + "\n")
}

func printUsage(w io.Writer) {
	if w == nil {
		w = os.Stdout
	}
	fmt.Fprintf(w, `%s version %s
%s

Usage:
  crypto_tool [options]
  crypto_tool -action <op> [options]

Actions (-action):
  encrypt         Encrypt input using authenticated AES-256-GCM (default)
  decrypt         Decrypt armored (FLOWENC:v1:...) or binary AES-256-GCM input
  gen-key         Generate a 256-bit cryptographically secure symmetric key
  gen-keypair     Generate an RSA, ECDSA (P-256), Ed25519, or OpenPGP keypair
  sign            Sign input using OpenSSL (PEM), OpenPGP, or PKCS#7/CMS
  verify          Verify detached signature or unwrap a FLOWSIGNED:v1:... envelope

General & I/O Options:
  -action <op>              Action to perform: encrypt, decrypt, gen-key, gen-keypair, sign, verify (default: "encrypt")
  -gen-key                  Shortcut for -action gen-key
  -in <path>                Input file path (omit or "-" for stdin)
  -out <path>               Output file path (omit or "-" for stdout; files written with 0600 permissions)
  -v, -version              Print version information and exit
  -h, -help, --help, -?     Show this help message and exit

Symmetric Encryption & Decryption Options:
  -key-file <path>          Path to file containing key/passphrase (recommended; avoids process table exposure)
  -secure-key, -key <str>   Passphrase or key for AES-256-GCM (warns on stderr; falls back to env vars)
  -binary                   Read/write raw binary ciphertext or signature bytes instead of text-armored format

Digital Signing Options (-action sign):
  -sig-type <fmt>           Signature format: openssl (default), pgp, or pkcs7
  -private-key, -priv <p>   Private key file path (PEM or OpenPGP)
  -passphrase <str>         Passphrase for encrypted private keys
  -cert <path>              X.509 certificate file path (PEM or DER; required for -sig-type pkcs7)
  -wrap                     Bundle signature and payload into a self-verifying FLOWSIGNED:v1:... envelope

Signature Verification Options (-action verify):
  -signature, -sig <path>   Detached signature file (auto-checks <in>.sig, <in>.asc, <in>.p7s when omitted)
  -public-key, -pub <path>  Public key file path (PEM or OpenPGP)
  -cert <path>              X.509 certificate file path (PEM or DER)
  -ca-cert <path>           Root/intermediate CA certificate file path for chain validation
  -keyring <path>           OpenPGP public keyring file path

Keypair & Certificate Generation Options (-action gen-keypair):
  -keypair-type <type>      Keypair algorithm: rsa (default), ecdsa, ed25519, or pgp
  -bits <n>                 RSA modulus bit length (default: 2048)
  -out-priv <path>          Output path for generated private key (default: "private_key.pem")
  -out-pub <path>           Output path for generated public key (default: "public_key.pem")
  -out-cert <path>          Optional output path to generate a 365-day self-signed X.509 certificate
  -cn <name>                Common Name (CN) for certificate or OpenPGP identity (default: "Flow Code Signer")

Environment Variables & Key Precedence:
  1. -secure-key / -key     Explicit CLI flag
  2. -key-file              Protected local key file (recommended for production/CI)
  3. FLOW_SECURE_KEY        Primary symmetric passphrase environment variable
  4. SECURE_KEY             Fallback symmetric passphrase environment variable

Examples:
  # Generate a 256-bit symmetric key and encrypt a pipeline XML file
  crypto_tool -gen-key -out master.key
  crypto_tool -action encrypt -in pipeline.xml -out pipeline.xml.enc -key-file master.key
  crypto_tool -action decrypt -in pipeline.xml.enc -out pipeline.xml -key-file master.key

  # Generate an RSA keypair with certificate, sign into a unified envelope, and verify
  crypto_tool -action gen-keypair -keypair-type rsa -out-priv priv.pem -out-pub pub.pem -out-cert cert.pem
  crypto_tool -action sign -in pipeline.xml -out pipeline.xml.signed -private-key priv.pem -wrap
  crypto_tool -action verify -in pipeline.xml.signed -public-key pub.pem -out verified.xml
`, currentProductMetadata.Title, currentProductMetadata.Version, currentProductMetadata.Description)
}

func isHelpArg(arg string) bool {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "help", "/?", "/h", "/help", "-?":
		return true
	default:
		return false
	}
}

func main() {
	helpFlag := flag.Bool("help", false, "Show command-line usage and options")
	helpShortFlag := flag.Bool("h", false, "Alias for -help")
	helpQFlag := flag.Bool("?", false, "Alias for -help")
	versionFlag := flag.Bool("version", false, "Show the current version of the CLI")
	versionShortFlag := flag.Bool("v", false, "Alias for -version")
	actionFlag := flag.String("action", "encrypt", "Action to perform: encrypt, decrypt, gen-key, sign, verify, gen-keypair")
	genKeyFlag := flag.Bool("gen-key", false, "Shortcut to generate a cryptographically secure key")
	inFileFlag := flag.String("in", "", "Input file path (or '-' / empty for stdin)")
	outFileFlag := flag.String("out", "", "Output file path (or '-' / empty for stdout)")
	keyFlag := flag.String("secure-key", "", "Key or passphrase for encryption/decryption (falls back to FLOW_SECURE_KEY)")
	keyAlias := flag.String("key", "", "Alias for -secure-key")
	keyFileFlag := flag.String("key-file", "", "Path to file containing key/passphrase for encryption/decryption (avoids exposing key in process listings)")
	binaryFlag := flag.Bool("binary", false, "Output raw binary ciphertext instead of armored text format")

	// Signature & Keypair flags
	sigTypeFlag := flag.String("sig-type", "openssl", "Signature type: openssl, pgp, or pkcs7")
	sigFileFlag := flag.String("signature", "", "Signature file path (or use alias -sig)")
	sigFileAlias := flag.String("sig", "", "Alias for -signature")
	pubKeyFlag := flag.String("public-key", "", "Public key file path (PEM, OpenPGP, or alias -pub)")
	pubKeyAlias := flag.String("pub", "", "Alias for -public-key")
	privKeyFlag := flag.String("private-key", "", "Private key file path (PEM, OpenPGP, or alias -priv)")
	privKeyAlias := flag.String("priv", "", "Alias for -private-key")
	certFlag := flag.String("cert", "", "X.509 Certificate file path (PEM or DER)")
	caCertFlag := flag.String("ca-cert", "", "Root CA certificate file path for chain validation")
	keyringFlag := flag.String("keyring", "", "OpenPGP public/private keyring file path")
	passphraseFlag := flag.String("passphrase", "", "Passphrase for encrypted private keys")
	wrapFlag := flag.Bool("wrap", false, "Wrap signed output into a unified FLOWSIGNED:v1: envelope with content")
	keypairType := flag.String("keypair-type", "rsa", "Keypair type for gen-keypair: rsa, ecdsa, ed25519, or pgp")
	keyBits := flag.Int("bits", 2048, "Bit length for RSA key generation")
	outPrivFlag := flag.String("out-priv", "private_key.pem", "Output file path for private key during gen-keypair")
	outPubFlag := flag.String("out-pub", "public_key.pem", "Output file path for public key during gen-keypair")
	outCertFlag := flag.String("out-cert", "", "Optional output path to generate a self-signed X.509 certificate during gen-keypair")
	cnFlag := flag.String("cn", "Flow Code Signer", "Common name for self-signed certificate or OpenPGP identity")

	flag.CommandLine.Usage = func() {
		printUsage(flag.CommandLine.Output())
	}

	if err := flag.CommandLine.Parse(os.Args[1:]); err != nil {
		return
	}

	if *helpFlag || *helpShortFlag || *helpQFlag || strings.EqualFold(strings.TrimSpace(*actionFlag), "help") || (flag.NArg() > 0 && isHelpArg(flag.Arg(0))) {
		printUsage(os.Stdout)
		return
	}

	if *versionFlag || *versionShortFlag {
		fmt.Printf("%s version %s\n%s\n", currentProductMetadata.Title, currentProductMetadata.Version, currentProductMetadata.Description)
		return
	}
	// Resolve aliases
	effectiveSigFile := *sigFileFlag
	if effectiveSigFile == "" {
		effectiveSigFile = *sigFileAlias
	}
	effectivePubKey := *pubKeyFlag
	if effectivePubKey == "" {
		effectivePubKey = *pubKeyAlias
	}
	effectivePrivKey := *privKeyFlag
	if effectivePrivKey == "" {
		effectivePrivKey = *privKeyAlias
	}

	action := strings.ToLower(strings.TrimSpace(*actionFlag))

	// 1. Handle Key Generation (Symmetric)
	if *genKeyFlag || action == "gen-key" {
		key, err := flowcrypto.GenerateSecureKey(32)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating secure key: %v\n", err)
			os.Exit(1)
		}
		if err := writeSecretOutput(*outFileFlag, []byte(key+"\n")); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing generated key: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// 2. Handle Asymmetric Keypair Generation
	if action == "gen-keypair" {
		var privBytes, pubBytes, certBytes []byte
		var err error

		switch strings.ToLower(*keypairType) {
		case "ecdsa":
			privBytes, pubBytes, err = flowcrypto.GenerateECDSAKeyPair("P-256")
		case "ed25519":
			privBytes, pubBytes, err = flowcrypto.GenerateEd25519KeyPair()
		case "pgp", "gpg", "openpgp":
			privBytes, pubBytes, err = flowcrypto.GenerateOpenPGPKeyPair(*cnFlag, "Flow Operator", "signer@flowcore.local")
		case "rsa", "":
			privBytes, pubBytes, err = flowcrypto.GenerateRSAKeyPair(*keyBits)
		default:
			fmt.Fprintf(os.Stderr, "Error: unsupported keypair type %q (expected rsa, ecdsa, ed25519, or pgp)\n", *keypairType)
			os.Exit(1)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating keypair: %v\n", err)
			os.Exit(1)
		}

		if err := os.WriteFile(*outPrivFlag, privBytes, 0600); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving private key to %s: %v\n", *outPrivFlag, err)
			os.Exit(1)
		}
		if err := os.WriteFile(*outPubFlag, pubBytes, 0600); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving public key to %s: %v\n", *outPubFlag, err)
			os.Exit(1)
		}
		fmt.Printf("Successfully generated %s keypair:\n  Private key: %s\n  Public key:  %s\n", *keypairType, *outPrivFlag, *outPubFlag)

		if *outCertFlag != "" {
			privKey, err := flowcrypto.ParsePrivateKeyPEM(privBytes)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error parsing private key for certificate: %v\n", err)
				os.Exit(1)
			}
			pubKey, _, err := flowcrypto.ParsePublicKeyOrCertPEM(pubBytes)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error parsing public key for certificate: %v\n", err)
				os.Exit(1)
			}
			certBytes, err = flowcrypto.GenerateSelfSignedCertificate(privKey, pubKey, *cnFlag, 365)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error generating self-signed certificate: %v\n", err)
				os.Exit(1)
			}
			if err := os.WriteFile(*outCertFlag, certBytes, 0600); err != nil {
				fmt.Fprintf(os.Stderr, "Error saving certificate to %s: %v\n", *outCertFlag, err)
				os.Exit(1)
			}
			fmt.Printf("  Certificate: %s\n", *outCertFlag)
		}
		return
	}

	// 3. Read Input
	inputBytes, err := readInput(*inFileFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input from %s: %v\n", *inFileFlag, err)
		os.Exit(1)
	}
	if len(inputBytes) == 0 {
		fmt.Fprintf(os.Stderr, "Error: input is empty\n")
		os.Exit(1)
	}

	// 4. Handle Digital Signing
	if action == "sign" {
		if effectivePrivKey == "" {
			fmt.Fprintf(os.Stderr, "Error: missing private key for signing. Specify -private-key (or -priv).\n")
			os.Exit(1)
		}
		privKeyBytes, err := os.ReadFile(effectivePrivKey) // #nosec G304 -- CLI-specified private key path
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading private key %s: %v\n", effectivePrivKey, err)
			os.Exit(1)
		}

		var certBytes []byte
		if *certFlag != "" {
			certBytes, err = os.ReadFile(*certFlag)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error reading certificate %s: %v\n", *certFlag, err)
				os.Exit(1)
			}
		}

		sigBytes, format, err := flowcrypto.SignData(inputBytes, *sigTypeFlag, privKeyBytes, certBytes, *passphraseFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Signing failed: %v\n", err)
			os.Exit(1)
		}

		finalOutput := signatureOutput(format, sigBytes, inputBytes, *wrapFlag, *binaryFlag)

		if err := writeOutput(*outFileFlag, finalOutput); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing signature output to %s: %v\n", *outFileFlag, err)
			os.Exit(1)
		}
		if *outFileFlag != "" && *outFileFlag != "-" {
			fmt.Printf("Successfully signed %s -> %s (format: %s)\n", *inFileFlag, *outFileFlag, format)
		}
		return
	}

	// 5. Handle Digital Signature Verification
	if action == "verify" {
		var keyOrCertBytes []byte
		if effectivePubKey != "" {
			keyOrCertBytes, err = os.ReadFile(effectivePubKey) // #nosec G304 -- CLI-specified public key path
		} else if *certFlag != "" {
			keyOrCertBytes, err = os.ReadFile(*certFlag)
		} else if *keyringFlag != "" {
			keyOrCertBytes, err = os.ReadFile(*keyringFlag)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading verification key/cert: %v\n", err)
			os.Exit(1)
		}

		var caCertBytes []byte
		if *caCertFlag != "" {
			caCertBytes, err = os.ReadFile(*caCertFlag)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error reading CA certificate %s: %v\n", *caCertFlag, err)
				os.Exit(1)
			}
		}

		if len(keyOrCertBytes) == 0 && len(caCertBytes) == 0 {
			fmt.Fprintf(os.Stderr, "Error: verification requires -public-key, -cert, -ca-cert, or -keyring\n")
			os.Exit(1)
		}

		// Check if input is a unified FLOWSIGNED envelope
		if flowcrypto.IsSignedPayload(inputBytes) {
			content, res, err := flowcrypto.VerifyPayloadAutoWithCA(inputBytes, keyOrCertBytes, caCertBytes)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Verification FAILED: %v\n", err)
				os.Exit(1)
			}
			if *outFileFlag == "-" {
				fmt.Fprintf(os.Stderr, "Signature VALID (%s via %s, Signer: %s)\n", res.Format, res.Algorithm, res.SignerInfo)
			} else {
				fmt.Printf("Signature VALID (%s via %s, Signer: %s)\n", res.Format, res.Algorithm, res.SignerInfo)
			}
			if *outFileFlag != "" {
				if err := writeOutput(*outFileFlag, content); err != nil {
					fmt.Fprintf(os.Stderr, "Error writing verified content to %s: %v\n", *outFileFlag, err)
					os.Exit(1)
				}
				if *outFileFlag != "-" {
					fmt.Printf("Extracted verified content to %s\n", *outFileFlag)
				}
			}
			return
		}

		// Otherwise, detached signature is expected
		if effectiveSigFile == "" {
			// Auto-check companion signature files (<input>.sig, <input>.asc, <input>.p7s)
			if *inFileFlag != "" && *inFileFlag != "-" {
				for _, ext := range []string{".sig", ".asc", ".p7s"} {
					if _, err := os.Stat(*inFileFlag + ext); err == nil {
						effectiveSigFile = *inFileFlag + ext
						break
					}
				}
			}
		}

		if effectiveSigFile == "" {
			fmt.Fprintf(os.Stderr, "Error: detached signature file not specified. Provide -signature (or -sig).\n")
			os.Exit(1)
		}

		sigBytes, err := os.ReadFile(effectiveSigFile) // #nosec G304 -- CLI-specified or companion signature file path
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading signature file %s: %v\n", effectiveSigFile, err)
			os.Exit(1)
		}

		res, err := flowcrypto.VerifyAutoWithCA(inputBytes, sigBytes, keyOrCertBytes, caCertBytes)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Verification FAILED: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Signature VALID (%s via %s, Signer: %s)\n", res.Format, res.Algorithm, res.SignerInfo)
		return
	}

	// 6. Resolve Encryption Key (for Encrypt/Decrypt)
	cliProvidedKey := *keyFlag
	if cliProvidedKey == "" {
		cliProvidedKey = *keyAlias
	}
	if cliProvidedKey != "" {
		fmt.Fprintf(os.Stderr, "[WARNING] Passing encryption keys via CLI flags (-key/-secure-key) may expose secrets in system process listings. Consider using the FLOW_SECURE_KEY environment variable or -key-file instead.\n")
	}
	effectiveKey := resolveSecureKeyWithFile(cliProvidedKey, *keyFileFlag)

	switch action {
	case "encrypt":
		if effectiveKey == "" {
			fmt.Fprintf(os.Stderr, "Error: missing encryption key. Specify -secure-key or set FLOW_SECURE_KEY environment variable.\n")
			os.Exit(1)
		}

		var outputBytes []byte
		if *binaryFlag {
			outputBytes, err = flowcrypto.EncryptBytes(inputBytes, effectiveKey)
		} else {
			var armored string
			armored, err = flowcrypto.EncryptArmored(inputBytes, effectiveKey)
			outputBytes = []byte(armored)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "Encryption error: %v\n", err)
			os.Exit(1)
		}

		if err := writeOutput(*outFileFlag, outputBytes); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output to %s: %v\n", *outFileFlag, err)
			os.Exit(1)
		}

		if *outFileFlag != "" && *outFileFlag != "-" {
			fmt.Printf("Successfully encrypted %s -> %s\n", *inFileFlag, *outFileFlag)
		}

	case "decrypt":
		if effectiveKey == "" {
			fmt.Fprintf(os.Stderr, "Error: missing decryption key. Specify -secure-key or set FLOW_SECURE_KEY environment variable.\n")
			os.Exit(1)
		}

		var decrypted []byte
		trimmed := bytes.TrimSpace(inputBytes)
		if !*binaryFlag && flowcrypto.IsEncryptedPayload(trimmed) {
			decrypted, err = flowcrypto.DecryptArmored(string(trimmed), effectiveKey)
		} else {
			decrypted, err = flowcrypto.DecryptBytes(inputBytes, effectiveKey)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "Decryption error: %v\n", err)
			os.Exit(1)
		}

		if err := writeOutput(*outFileFlag, decrypted); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output to %s: %v\n", *outFileFlag, err)
			os.Exit(1)
		}

		if *outFileFlag != "" && *outFileFlag != "-" {
			fmt.Printf("Successfully decrypted %s -> %s\n", *inFileFlag, *outFileFlag)
		}

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown action %q (supported: encrypt, decrypt, gen-key, sign, verify, gen-keypair)\n", action)
		os.Exit(1)
	}
}
