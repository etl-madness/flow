package flowcore

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	krb5client "github.com/jcmturner/gokrb5/v8/client"
	krb5config "github.com/jcmturner/gokrb5/v8/config"
	"github.com/jcmturner/gokrb5/v8/credentials"
	"github.com/jcmturner/gokrb5/v8/keytab"
	"github.com/jcmturner/gokrb5/v8/spnego"
)

// Krb5AuthOptions holds Kerberos authentication parameters shared across
// HDFS RPC, WebHDFS/Knox SPNEGO, HiveServer2, and YARN/Livy clients.
type Krb5AuthOptions struct {
	ConfigPath string // Path to krb5.conf (falls back to KRB5_CONFIG or /etc/krb5.conf)
	CCachePath string // Path to credential cache (falls back to KRB5CCNAME; strips FILE: prefix)
	KeytabPath string // Path to keytab file (falls back to KRB5_KTNAME; strips FILE: prefix)
	Principal  string // Kerberos username / principal (falls back to ResolveKerberosPrincipalUser)
	Realm      string // Kerberos realm (falls back to AD_REALM or krb5.conf default_realm)
	Password   string // Optional password for password-based Kerberos login
}

// NewKerberosClient constructs and authenticates a gokrb5 client using keytab,
// credential cache (ccache), or username/password credentials.
func NewKerberosClient(opts Krb5AuthOptions) (*krb5client.Client, error) {
	cfgPath := strings.TrimSpace(opts.ConfigPath)
	if cfgPath == "" {
		cfgPath = strings.TrimSpace(os.Getenv("KRB5_CONFIG"))
	}
	if cfgPath == "" {
		cfgPath = "/etc/krb5.conf"
	}

	krbCfg, err := krb5config.Load(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("failed loading krb5 config %q: %w", cfgPath, err)
	}

	ktPath := StripKrb5FilePrefix(opts.KeytabPath)
	if ktPath == "" {
		ktPath = StripKrb5FilePrefix(os.Getenv("KRB5_KTNAME"))
	}

	ccPath := StripKrb5FilePrefix(opts.CCachePath)
	if ccPath == "" {
		ccPath = StripKrb5FilePrefix(os.Getenv("KRB5CCNAME"))
	}

	principal := strings.TrimSpace(opts.Principal)
	realm := strings.TrimSpace(opts.Realm)
	if atIdx := strings.IndexByte(principal, '@'); atIdx > 0 {
		if realm == "" {
			realm = strings.TrimSpace(principal[atIdx+1:])
		}
		principal = strings.TrimSpace(principal[:atIdx])
	}
	if principal == "" {
		principal = ResolveKerberosPrincipalUser()
	}
	if realm == "" {
		realm = strings.TrimSpace(os.Getenv("AD_REALM"))
	}
	if realm == "" {
		realm = DefaultRealmFromKrb5Conf(cfgPath)
	}

	// 1. Keytab authentication (preferred for unattended ETL services)
	if ktPath != "" {
		if principal == "" || realm == "" {
			return nil, fmt.Errorf("kerberos keytab auth requires principal and realm")
		}
		kt, err := keytab.Load(ktPath)
		if err != nil {
			return nil, fmt.Errorf("failed loading kerberos keytab %q: %w", ktPath, err)
		}
		cli := krb5client.NewWithKeytab(principal, realm, kt, krbCfg, krb5client.DisablePAFXFAST(true))
		if err := cli.Login(); err != nil {
			return nil, fmt.Errorf("kerberos keytab login failed: %w", err)
		}
		return cli, nil
	}

	// 2. Credential cache (kinit / ccache)
	if ccPath != "" {
		cc, err := credentials.LoadCCache(ccPath)
		if err != nil {
			return nil, fmt.Errorf("failed loading kerberos ccache %q: %w", ccPath, err)
		}
		cli, err := krb5client.NewFromCCache(cc, krbCfg, krb5client.DisablePAFXFAST(true))
		if err != nil {
			return nil, fmt.Errorf("failed initializing kerberos client from ccache: %w", err)
		}
		return cli, nil
	}

	// 3. Password authentication
	if principal != "" && realm != "" && opts.Password != "" {
		cli := krb5client.NewWithPassword(principal, realm, opts.Password, krbCfg, krb5client.DisablePAFXFAST(true))
		if err := cli.Login(); err != nil {
			return nil, fmt.Errorf("kerberos password login failed: %w", err)
		}
		return cli, nil
	}

	return nil, fmt.Errorf("kerberos authentication requires keytab, ccache (KRB5CCNAME), or principal+password")
}

type spnegoRoundTripper struct {
	client *spnego.Client
}

func (rt *spnegoRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return rt.client.Do(req)
}

// NewSPNEGOHTTPClient returns an *http.Client that transparently negotiates
// SPNEGO/Kerberos authentication for WebHDFS, Apache Knox, and YARN/Livy REST APIs.
func NewSPNEGOHTTPClient(base *http.Client, krb *krb5client.Client, spn string) *http.Client {
	if base == nil {
		base = &http.Client{}
	}
	sc := spnego.NewClient(krb, base, spn)
	return &http.Client{
		Transport:     &spnegoRoundTripper{client: sc},
		Timeout:       base.Timeout,
		CheckRedirect: base.CheckRedirect,
		Jar:           base.Jar,
	}
}
