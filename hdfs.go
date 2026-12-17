package flowcore

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/user"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/colinmarc/hdfs/v2"
	krb5client "github.com/jcmturner/gokrb5/v8/client"
)

// HDFSFileInfo describes a file or directory entry on HDFS or WebHDFS.
type HDFSFileInfo struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	IsDir   bool      `json:"is_dir"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mod_time"`
	Owner   string    `json:"owner,omitempty"`
	Group   string    `json:"group,omitempty"`
	Mode    string    `json:"mode,omitempty"`
}

// HDFSStore provides a unified streaming filesystem interface over both
// native HDFS RPC (colinmarc/hdfs/v2) and WebHDFS / HttpFS / Apache Knox REST APIs.
type HDFSStore interface {
	List(ctx context.Context, remotePath string) ([]HDFSFileInfo, error)
	OpenReader(ctx context.Context, remotePath string) (io.ReadCloser, error)
	OpenWriter(ctx context.Context, remotePath string, overwrite bool) (io.WriteCloser, error)
	MkdirAll(ctx context.Context, remotePath string) error
	Remove(ctx context.Context, remotePath string, recursive bool) error
	Rename(ctx context.Context, oldPath, newPath string) error
	Stat(ctx context.Context, remotePath string) (HDFSFileInfo, error)
	Close() error
}

func defaultHadoopUser() string {
	if u := strings.TrimSpace(os.Getenv("HADOOP_USER_NAME")); u != "" {
		return u
	}
	if cur, err := user.Current(); err == nil && cur != nil && cur.Username != "" {
		return cur.Username
	}
	if u := strings.TrimSpace(os.Getenv("USER")); u != "" {
		return u
	}
	if u := strings.TrimSpace(os.Getenv("USERNAME")); u != "" {
		return u
	}
	return "hadoop"
}

func joinHDFSPath(basePath, relPath string) string {
	relPath = strings.TrimSpace(relPath)
	if strings.HasPrefix(relPath, "/") {
		return path.Clean(relPath)
	}
	base := strings.TrimSpace(basePath)
	if base == "" {
		base = "/"
	}
	if !strings.HasPrefix(base, "/") {
		base = "/" + base
	}
	if relPath == "" {
		return path.Clean(base)
	}
	return path.Clean(path.Join(base, relPath))
}

func krbOptsFromQuery(q url.Values, fallbackUser, fallbackPass string) Krb5AuthOptions {
	principal := strings.TrimSpace(q.Get("principal"))
	if principal == "" {
		principal = fallbackUser
	}
	password := strings.TrimSpace(q.Get("password"))
	if password == "" {
		password = fallbackPass
	}
	return Krb5AuthOptions{
		ConfigPath: q.Get("krb5_conf"),
		CCachePath: q.Get("ccache"),
		KeytabPath: q.Get("keytab"),
		Principal:  principal,
		Realm:      q.Get("realm"),
		Password:   password,
	}
}

// --- Native HDFS RPC Backend (github.com/colinmarc/hdfs/v2) ---

type nativeHDFSStore struct {
	client   *hdfs.Client
	krb      *krb5client.Client
	basePath string
}

// OpenNativeHDFS opens a native HDFS RPC client.
// Supported DSN forms:
//   - hdfs://nn1:8020,nn2:8020/basepath?user=etl&auth=kerberos&spn=nn/_HOST
//   - nn1:8020,nn2:8020
func OpenNativeHDFS(connStr string) (HDFSStore, error) {
	raw := strings.TrimSpace(connStr)
	if raw == "" {
		return nil, fmt.Errorf("hdfs connection string cannot be empty")
	}

	var addresses []string
	var basePath string
	var query url.Values
	var urlUser, urlPass string

	if strings.Contains(raw, "://") {
		// Split authority manually because Go's url.Parse rejects comma-separated HA hosts with ports in some forms
		schemeIdx := strings.Index(raw, "://")
		rest := raw[schemeIdx+3:]
		queryStr := ""
		if qIdx := strings.IndexByte(rest, '?'); qIdx >= 0 {
			queryStr = rest[qIdx+1:]
			rest = rest[:qIdx]
		}
		authority := rest
		if sIdx := strings.IndexByte(rest, '/'); sIdx >= 0 {
			authority = rest[:sIdx]
			basePath = rest[sIdx:]
		}
		if atIdx := strings.LastIndexByte(authority, '@'); atIdx >= 0 {
			userInfo := authority[:atIdx]
			authority = authority[atIdx+1:]
			if colonIdx := strings.IndexByte(userInfo, ':'); colonIdx >= 0 {
				urlUser = userInfo[:colonIdx]
				urlPass = userInfo[colonIdx+1:]
			} else {
				urlUser = userInfo
			}
		}
		for _, addr := range strings.Split(authority, ",") {
			addr = strings.TrimSpace(addr)
			if addr != "" {
				addresses = append(addresses, addr)
			}
		}
		if queryStr != "" {
			var err error
			query, err = url.ParseQuery(queryStr)
			if err != nil {
				return nil, fmt.Errorf("invalid hdfs query parameters: %w", err)
			}
		}
	} else {
		for _, addr := range strings.Split(raw, ",") {
			addr = strings.TrimSpace(addr)
			if addr != "" {
				addresses = append(addresses, addr)
			}
		}
	}

	if len(addresses) == 0 {
		return nil, fmt.Errorf("hdfs connection string must specify at least one NameNode address")
	}
	if query == nil {
		query = url.Values{}
	}

	hdfsUser := strings.TrimSpace(query.Get("user"))
	if hdfsUser == "" {
		hdfsUser = urlUser
	}
	if hdfsUser == "" {
		hdfsUser = defaultHadoopUser()
	}

	opts := hdfs.ClientOptions{
		Addresses: addresses,
		User:      hdfsUser,
	}

	var krbCli *krb5client.Client
	authMode := strings.ToLower(strings.TrimSpace(query.Get("auth")))
	if authMode == "kerberos" || authMode == "krb5" {
		var err error
		krbCli, err = NewKerberosClient(krbOptsFromQuery(query, urlUser, urlPass))
		if err != nil {
			return nil, fmt.Errorf("hdfs kerberos initialization failed: %w", err)
		}
		opts.KerberosClient = krbCli
		spn := strings.TrimSpace(query.Get("spn"))
		if spn == "" {
			spn = "nn/_HOST"
		}
		opts.KerberosServicePrincipleName = spn
		opts.DataTransferProtection = strings.TrimSpace(query.Get("data_transfer_protection"))
	}

	cli, err := hdfs.NewClient(opts)
	if err != nil {
		if krbCli != nil {
			krbCli.Destroy()
		}
		return nil, fmt.Errorf("failed creating hdfs client: %w", err)
	}

	return &nativeHDFSStore{
		client:   cli,
		krb:      krbCli,
		basePath: basePath,
	}, nil
}

func (s *nativeHDFSStore) resolve(p string) string {
	return joinHDFSPath(s.basePath, p)
}

func (s *nativeHDFSStore) List(_ context.Context, remotePath string) ([]HDFSFileInfo, error) {
	full := s.resolve(remotePath)
	entries, err := s.client.ReadDir(full)
	if err != nil {
		return nil, err
	}
	out := make([]HDFSFileInfo, 0, len(entries))
	for _, fi := range entries {
		info := HDFSFileInfo{
			Name:    fi.Name(),
			Path:    path.Join(full, fi.Name()),
			IsDir:   fi.IsDir(),
			Size:    fi.Size(),
			ModTime: fi.ModTime().UTC(),
			Mode:    fi.Mode().String(),
		}
		if hfi, ok := fi.(*hdfs.FileInfo); ok {
			info.Owner = hfi.Owner()
			info.Group = hfi.OwnerGroup()
		}
		out = append(out, info)
	}
	return out, nil
}

func (s *nativeHDFSStore) Stat(_ context.Context, remotePath string) (HDFSFileInfo, error) {
	full := s.resolve(remotePath)
	fi, err := s.client.Stat(full)
	if err != nil {
		return HDFSFileInfo{}, err
	}
	info := HDFSFileInfo{
		Name:    fi.Name(),
		Path:    full,
		IsDir:   fi.IsDir(),
		Size:    fi.Size(),
		ModTime: fi.ModTime().UTC(),
		Mode:    fi.Mode().String(),
	}
	if hfi, ok := fi.(*hdfs.FileInfo); ok {
		info.Owner = hfi.Owner()
		info.Group = hfi.OwnerGroup()
	}
	return info, nil
}

func (s *nativeHDFSStore) OpenReader(_ context.Context, remotePath string) (io.ReadCloser, error) {
	return s.client.Open(s.resolve(remotePath))
}

func (s *nativeHDFSStore) OpenWriter(_ context.Context, remotePath string, overwrite bool) (io.WriteCloser, error) {
	full := s.resolve(remotePath)
	if overwrite {
		_ = s.client.Remove(full)
	}
	return s.client.Create(full)
}

func (s *nativeHDFSStore) MkdirAll(_ context.Context, remotePath string) error {
	return s.client.MkdirAll(s.resolve(remotePath), 0755)
}

func (s *nativeHDFSStore) Remove(_ context.Context, remotePath string, recursive bool) error {
	full := s.resolve(remotePath)
	if recursive {
		return s.client.RemoveAll(full)
	}
	return s.client.Remove(full)
}

func (s *nativeHDFSStore) Rename(_ context.Context, oldPath, newPath string) error {
	return s.client.Rename(s.resolve(oldPath), s.resolve(newPath))
}

func (s *nativeHDFSStore) Close() error {
	var err error
	if s.client != nil {
		err = s.client.Close()
	}
	if s.krb != nil {
		s.krb.Destroy()
	}
	return err
}

// --- WebHDFS / HttpFS / Apache Knox Backend ---

type webHDFSStore struct {
	baseEndpoint string // e.g. http://namenode:9870/webhdfs/v1
	basePath     string
	userName     string
	basicUser    string
	basicPass    string
	client       *http.Client
	noRedirCli   *http.Client
	krb          *krb5client.Client
}

// OpenWebHDFS opens a WebHDFS / HttpFS / Knox REST client.
// Supported DSN forms:
//   - http://namenode:9870/webhdfs/v1?user=etl
//   - https://knox:8443/gateway/default/webhdfs/v1?auth=kerberos&spn=HTTP/knox.example.com
//   - webhdfs://namenode:9870/basepath?user=etl
//   - swebhdfs://namenode:9871/basepath?user=etl&tls_insecure_skip_verify=true
func OpenWebHDFS(connStr string) (HDFSStore, error) {
	raw := strings.TrimSpace(connStr)
	if raw == "" {
		return nil, fmt.Errorf("webhdfs connection string cannot be empty")
	}

	switch {
	case strings.HasPrefix(strings.ToLower(raw), "webhdfs://"):
		raw = "http://" + raw[len("webhdfs://"):]
	case strings.HasPrefix(strings.ToLower(raw), "swebhdfs://"):
		raw = "https://" + raw[len("swebhdfs://"):]
	case !strings.Contains(raw, "://"):
		raw = "http://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid webhdfs URL: %w", err)
	}

	q := u.Query()
	var basicUser, basicPass string
	if u.User != nil {
		basicUser = u.User.Username()
		basicPass, _ = u.User.Password()
		u.User = nil
	}

	// Split endpoint prefix (/webhdfs/v1 or Knox /gateway/.../webhdfs/v1) from optional basePath
	endpointPath := u.Path
	basePath := ""
	lowerPath := strings.ToLower(endpointPath)
	if idx := strings.Index(lowerPath, "/webhdfs/v1"); idx >= 0 {
		end := idx + len("/webhdfs/v1")
		basePath = endpointPath[end:]
		endpointPath = endpointPath[:end]
	} else {
		basePath = endpointPath
		endpointPath = "/webhdfs/v1"
	}

	baseEndpoint := fmt.Sprintf("%s://%s%s", u.Scheme, u.Host, strings.TrimSuffix(endpointPath, "/"))

	tr := &http.Transport{}
	if defTr, ok := http.DefaultTransport.(*http.Transport); ok {
		tr = defTr.Clone()
	}
	if strings.EqualFold(q.Get("tls_insecure_skip_verify"), "true") {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // #nosec G402 -- explicit operator opt-in
	}

	timeout := 60 * time.Second
	if ts := strings.TrimSpace(q.Get("timeout")); ts != "" {
		if d, dErr := time.ParseDuration(ts); dErr == nil && d > 0 {
			timeout = d
		}
	}

	httpCli := &http.Client{Transport: tr, Timeout: timeout}
	noRedirCli := &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	var krbCli *krb5client.Client
	authMode := strings.ToLower(strings.TrimSpace(q.Get("auth")))
	if authMode == "kerberos" || authMode == "krb5" || authMode == "spnego" {
		krbCli, err = NewKerberosClient(krbOptsFromQuery(q, basicUser, basicPass))
		if err != nil {
			return nil, fmt.Errorf("webhdfs kerberos initialization failed: %w", err)
		}
		spn := strings.TrimSpace(q.Get("spn"))
		httpCli = NewSPNEGOHTTPClient(httpCli, krbCli, spn)
		noRedirCli = NewSPNEGOHTTPClient(noRedirCli, krbCli, spn)
	}

	userName := strings.TrimSpace(q.Get("user"))
	if userName == "" {
		userName = strings.TrimSpace(q.Get("user.name"))
	}
	if userName == "" && basicUser != "" {
		userName = basicUser
	}
	if userName == "" && krbCli == nil {
		userName = defaultHadoopUser()
	}

	return &webHDFSStore{
		baseEndpoint: baseEndpoint,
		basePath:     basePath,
		userName:     userName,
		basicUser:    basicUser,
		basicPass:    basicPass,
		client:       httpCli,
		noRedirCli:   noRedirCli,
		krb:          krbCli,
	}, nil
}

func (s *webHDFSStore) buildURL(remotePath, op string, extra map[string]string) string {
	full := joinHDFSPath(s.basePath, remotePath)
	vals := url.Values{}
	vals.Set("op", op)
	if s.userName != "" && s.krb == nil {
		vals.Set("user.name", s.userName)
	}
	for k, v := range extra {
		vals.Set(k, v)
	}
	return fmt.Sprintf("%s%s?%s", s.baseEndpoint, full, vals.Encode())
}

func (s *webHDFSStore) applyAuth(req *http.Request) {
	if s.basicUser != "" && s.basicPass != "" && s.krb == nil {
		req.SetBasicAuth(s.basicUser, s.basicPass)
	}
}

type webHDFSFileStatus struct {
	PathSuffix       string `json:"pathSuffix"`
	Type             string `json:"type"`
	Length           int64  `json:"length"`
	ModificationTime int64  `json:"modificationTime"`
	Owner            string `json:"owner"`
	Group            string `json:"group"`
	Permission       string `json:"permission"`
}

func webHDFSRemoteError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var parsed struct {
		RemoteException struct {
			Exception string `json:"exception"`
			Message   string `json:"message"`
		} `json:"RemoteException"`
	}
	if json.Unmarshal(body, &parsed) == nil && parsed.RemoteException.Message != "" {
		return fmt.Errorf("webhdfs HTTP %d (%s): %s", resp.StatusCode, parsed.RemoteException.Exception, parsed.RemoteException.Message)
	}
	return fmt.Errorf("webhdfs HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
}

func (s *webHDFSStore) List(ctx context.Context, remotePath string) ([]HDFSFileInfo, error) {
	full := joinHDFSPath(s.basePath, remotePath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.buildURL(remotePath, "LISTSTATUS", nil), nil)
	if err != nil {
		return nil, err
	}
	s.applyAuth(req)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, webHDFSRemoteError(resp)
	}
	var payload struct {
		FileStatuses struct {
			FileStatus []webHDFSFileStatus `json:"FileStatus"`
		} `json:"FileStatuses"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("webhdfs LISTSTATUS decode error: %w", err)
	}
	out := make([]HDFSFileInfo, 0, len(payload.FileStatuses.FileStatus))
	for _, st := range payload.FileStatuses.FileStatus {
		out = append(out, HDFSFileInfo{
			Name:    st.PathSuffix,
			Path:    path.Join(full, st.PathSuffix),
			IsDir:   strings.EqualFold(st.Type, "DIRECTORY"),
			Size:    st.Length,
			ModTime: time.UnixMilli(st.ModificationTime).UTC(),
			Owner:   st.Owner,
			Group:   st.Group,
			Mode:    st.Permission,
		})
	}
	return out, nil
}

func (s *webHDFSStore) Stat(ctx context.Context, remotePath string) (HDFSFileInfo, error) {
	full := joinHDFSPath(s.basePath, remotePath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.buildURL(remotePath, "GETFILESTATUS", nil), nil)
	if err != nil {
		return HDFSFileInfo{}, err
	}
	s.applyAuth(req)
	resp, err := s.client.Do(req)
	if err != nil {
		return HDFSFileInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return HDFSFileInfo{}, webHDFSRemoteError(resp)
	}
	var payload struct {
		FileStatus webHDFSFileStatus `json:"FileStatus"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return HDFSFileInfo{}, fmt.Errorf("webhdfs GETFILESTATUS decode error: %w", err)
	}
	st := payload.FileStatus
	name := st.PathSuffix
	if name == "" {
		name = path.Base(full)
	}
	return HDFSFileInfo{
		Name:    name,
		Path:    full,
		IsDir:   strings.EqualFold(st.Type, "DIRECTORY"),
		Size:    st.Length,
		ModTime: time.UnixMilli(st.ModificationTime).UTC(),
		Owner:   st.Owner,
		Group:   st.Group,
		Mode:    st.Permission,
	}, nil
}

func (s *webHDFSStore) OpenReader(ctx context.Context, remotePath string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.buildURL(remotePath, "OPEN", nil), nil)
	if err != nil {
		return nil, err
	}
	s.applyAuth(req)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		return nil, webHDFSRemoteError(resp)
	}
	return resp.Body, nil
}

type webHDFSWriter struct {
	pw     *io.PipeWriter
	doneCh chan error
}

func (w *webHDFSWriter) Write(p []byte) (int, error) {
	return w.pw.Write(p)
}

func (w *webHDFSWriter) Close() error {
	closeErr := w.pw.Close()
	uploadErr := <-w.doneCh
	if uploadErr != nil {
		return uploadErr
	}
	return closeErr
}

func (s *webHDFSStore) OpenWriter(ctx context.Context, remotePath string, overwrite bool) (io.WriteCloser, error) {
	// Step 1: Request redirect Location from NameNode without sending body
	req1, err := http.NewRequestWithContext(ctx, http.MethodPut, s.buildURL(remotePath, "CREATE", map[string]string{
		"overwrite": strconv.FormatBool(overwrite),
	}), nil)
	if err != nil {
		return nil, err
	}
	s.applyAuth(req1)
	resp1, err := s.noRedirCli.Do(req1)
	if err != nil {
		return nil, err
	}
	defer resp1.Body.Close()

	targetURL := ""
	if resp1.StatusCode == http.StatusTemporaryRedirect || resp1.StatusCode == http.StatusFound || resp1.StatusCode == http.StatusSeeOther {
		targetURL = resp1.Header.Get("Location")
		if targetURL == "" {
			return nil, fmt.Errorf("webhdfs CREATE redirect missing Location header")
		}
	} else if resp1.StatusCode != http.StatusCreated && resp1.StatusCode != http.StatusOK {
		return nil, webHDFSRemoteError(resp1)
	} else {
		// Server accepted directly without redirect (e.g. proxy)
		targetURL = s.buildURL(remotePath, "CREATE", map[string]string{"overwrite": strconv.FormatBool(overwrite)})
	}

	// Step 2: Stream request body directly to DataNode via io.Pipe
	pr, pw := io.Pipe()
	doneCh := make(chan error, 1)

	go func() {
		req2, rErr := http.NewRequestWithContext(ctx, http.MethodPut, targetURL, pr)
		if rErr != nil {
			_ = pr.CloseWithError(rErr)
			doneCh <- rErr
			return
		}
		req2.Header.Set("Content-Type", "application/octet-stream")
		s.applyAuth(req2)
		resp2, doErr := s.client.Do(req2)
		if doErr != nil {
			_ = pr.CloseWithError(doErr)
			doneCh <- doErr
			return
		}
		defer resp2.Body.Close()
		if resp2.StatusCode != http.StatusCreated && resp2.StatusCode != http.StatusOK {
			err := webHDFSRemoteError(resp2)
			_ = pr.CloseWithError(err)
			doneCh <- err
			return
		}
		doneCh <- nil
	}()

	return &webHDFSWriter{pw: pw, doneCh: doneCh}, nil
}

func (s *webHDFSStore) MkdirAll(ctx context.Context, remotePath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, s.buildURL(remotePath, "MKDIRS", nil), nil)
	if err != nil {
		return err
	}
	s.applyAuth(req)
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return webHDFSRemoteError(resp)
	}
	return nil
}

func (s *webHDFSStore) Remove(ctx context.Context, remotePath string, recursive bool) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, s.buildURL(remotePath, "DELETE", map[string]string{
		"recursive": strconv.FormatBool(recursive),
	}), nil)
	if err != nil {
		return err
	}
	s.applyAuth(req)
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return webHDFSRemoteError(resp)
	}
	return nil
}

func (s *webHDFSStore) Rename(ctx context.Context, oldPath, newPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, s.buildURL(oldPath, "RENAME", map[string]string{
		"destination": joinHDFSPath(s.basePath, newPath),
	}), nil)
	if err != nil {
		return err
	}
	s.applyAuth(req)
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return webHDFSRemoteError(resp)
	}
	return nil
}

func (s *webHDFSStore) Close() error {
	if s.krb != nil {
		s.krb.Destroy()
	}
	return nil
}
