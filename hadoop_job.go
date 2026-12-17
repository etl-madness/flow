package flowcore

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	krb5client "github.com/jcmturner/gokrb5/v8/client"
)

func (e *Executor) executeHadoopJobNode(ctx context.Context, elem HadoopJobElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}
	appendRes := func(r ScriptResult) {
		r.Duration = time.Since(startTime).String()
		e.appendResult(results, r)
	}

	timeout := 30 * time.Minute
	if strings.TrimSpace(elem.Timeout) != "" {
		if d, err := time.ParseDuration(strings.TrimSpace(elem.Timeout)); err == nil && d > 0 {
			timeout = d
		}
	}
	jobCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	pollInterval := 3 * time.Second
	if strings.TrimSpace(elem.PollInterval) != "" {
		if d, err := time.ParseDuration(strings.TrimSpace(elem.PollInterval)); err == nil && d > 0 {
			pollInterval = d
		}
	}

	baseURL := strings.TrimSuffix(strings.TrimSpace(e.registry.InterpolateVars(elem.URL)), "/")
	if baseURL == "" {
		res.ReturnCode = "hadoop_job missing required 'url' attribute"
		appendRes(res)
		return true
	}

	tr := &http.Transport{}
	if defTr, ok := http.DefaultTransport.(*http.Transport); ok {
		tr = defTr.Clone()
	}
	if elem.TLSInsecure {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // #nosec G402 -- explicit operator opt-in
	}
	client := &http.Client{Transport: tr, Timeout: 60 * time.Second}

	var krbCli *krb5client.Client
	authMode := strings.ToLower(strings.TrimSpace(e.registry.InterpolateVars(elem.Auth)))
	user := e.registry.InterpolateVars(elem.User)
	pass := e.registry.InterpolateVars(elem.Password)
	if authMode == "kerberos" || authMode == "krb5" || authMode == "spnego" {
		var err error
		krbCli, err = NewKerberosClient(Krb5AuthOptions{
			ConfigPath: e.registry.InterpolateVars(elem.Krb5Conf),
			CCachePath: e.registry.InterpolateVars(elem.CCache),
			KeytabPath: e.registry.InterpolateVars(elem.Keytab),
			Principal:  e.registry.InterpolateVars(elem.Principal),
			Realm:      e.registry.InterpolateVars(elem.Realm),
			Password:   pass,
		})
		if err != nil {
			res.ReturnCode = fmt.Sprintf("hadoop_job kerberos init failed: %v", err)
			appendRes(res)
			return true
		}
		defer krbCli.Destroy()
		client = NewSPNEGOHTTPClient(client, krbCli, e.registry.InterpolateVars(elem.SPN))
	}

	doJSON := func(reqCtx context.Context, method, endpoint string, body []byte) (int, []byte, error) {
		var bodyReader io.Reader
		if body != nil {
			bodyReader = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(reqCtx, method, endpoint, bodyReader)
		if err != nil {
			return 0, nil, err
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Accept", "application/json")
		if authMode == "basic" || (authMode == "" && user != "" && pass != "") {
			req.SetBasicAuth(user, pass)
		}
		resp, err := client.Do(req)
		if err != nil {
			return 0, nil, err
		}
		defer resp.Body.Close()
		respBytes, rErr := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
		return resp.StatusCode, respBytes, rErr
	}

	engine := strings.ToLower(strings.TrimSpace(elem.Engine))
	if engine == "" {
		engine = "livy"
	}

	var jobID, finalOut string
	var err error
	switch engine {
	case "livy":
		jobID, finalOut, err = e.runLivyBatch(jobCtx, elem, baseURL, pollInterval, doJSON)
	case "yarn":
		jobID, finalOut, err = e.runYARNApplication(jobCtx, elem, baseURL, pollInterval, doJSON)
	default:
		err = fmt.Errorf("unsupported hadoop_job engine %q (expected 'livy' or 'yarn')", engine)
	}

	if jobID != "" && elem.JobIDVar != "" {
		e.registry.SetVar(elem.JobIDVar, jobID)
	}
	if err != nil {
		res.ReturnCode = err.Error()
		res.ResultsString = finalOut
		appendRes(res)
		return true
	}

	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("Hadoop %s job %s completed", engine, jobID)
	e.storeScriptOutput(elem.OutputVar, finalOut)
	appendRes(res)
	return false
}

func (e *Executor) runLivyBatch(
	ctx context.Context,
	elem HadoopJobElement,
	baseURL string,
	pollInterval time.Duration,
	doJSON func(context.Context, string, string, []byte) (int, []byte, error),
) (string, string, error) {
	var payloadBytes []byte
	if raw := strings.TrimSpace(elem.Payload); raw != "" {
		payloadBytes = []byte(e.registry.InterpolateVars(raw))
	} else {
		body := map[string]any{
			"file": e.registry.InterpolateVars(elem.File),
		}
		if cn := strings.TrimSpace(e.registry.InterpolateVars(elem.ClassName)); cn != "" {
			body["className"] = cn
		}
		if name := strings.TrimSpace(e.registry.InterpolateVars(elem.JobName)); name != "" {
			body["name"] = name
		}
		if q := strings.TrimSpace(e.registry.InterpolateVars(elem.Queue)); q != "" {
			body["queue"] = q
		}
		if argsStr := strings.TrimSpace(e.registry.InterpolateVars(elem.Args)); argsStr != "" {
			var parsedArgs []string
			if strings.HasPrefix(argsStr, "[") && json.Unmarshal([]byte(argsStr), &parsedArgs) == nil {
				body["args"] = parsedArgs
			} else {
				parts := strings.Split(argsStr, ",")
				for i := range parts {
					parts[i] = strings.TrimSpace(parts[i])
				}
				body["args"] = parts
			}
		}
		if confStr := strings.TrimSpace(e.registry.InterpolateVars(elem.Conf)); confStr != "" {
			var confMap map[string]any
			if err := json.Unmarshal([]byte(confStr), &confMap); err != nil {
				return "", "", fmt.Errorf("livy invalid conf JSON: %w", err)
			}
			body["conf"] = confMap
		}
		var err error
		payloadBytes, err = json.Marshal(body)
		if err != nil {
			return "", "", fmt.Errorf("livy marshal payload error: %w", err)
		}
	}

	status, respBytes, err := doJSON(ctx, http.MethodPost, baseURL+"/batches", payloadBytes)
	if err != nil {
		return "", "", fmt.Errorf("livy submit error: %w", err)
	}
	if status < 200 || status >= 300 {
		return "", string(respBytes), fmt.Errorf("livy submit HTTP %d: %s", status, strings.TrimSpace(string(respBytes)))
	}

	var created struct {
		ID    int    `json:"id"`
		State string `json:"state"`
	}
	if err := json.Unmarshal(respBytes, &created); err != nil {
		return "", string(respBytes), fmt.Errorf("livy decode submit response: %w", err)
	}
	batchID := strconv.Itoa(created.ID)
	if !elem.Wait {
		return batchID, string(respBytes), nil
	}

	for {
		stCode, stBytes, stErr := doJSON(ctx, http.MethodGet, fmt.Sprintf("%s/batches/%s/state", baseURL, batchID), nil)
		if stErr != nil {
			if ctx.Err() != nil {
				killCtx, killCancel := context.WithTimeout(context.Background(), 5*time.Second)
				_, _, _ = doJSON(killCtx, http.MethodDelete, fmt.Sprintf("%s/batches/%s", baseURL, batchID), nil)
				killCancel()
				return batchID, "", ctx.Err()
			}
			return batchID, "", fmt.Errorf("livy state poll error: %w", stErr)
		}
		if stCode < 200 || stCode >= 300 {
			return batchID, string(stBytes), fmt.Errorf("livy state HTTP %d: %s", stCode, strings.TrimSpace(string(stBytes)))
		}
		var stateResp struct {
			State string `json:"state"`
		}
		if err := json.Unmarshal(stBytes, &stateResp); err != nil {
			return batchID, string(stBytes), fmt.Errorf("livy decode state: %w", err)
		}
		switch strings.ToLower(strings.TrimSpace(stateResp.State)) {
		case "success":
			return batchID, string(stBytes), nil
		case "dead", "killed", "error":
			_, logBytes, _ := doJSON(context.Background(), http.MethodGet, fmt.Sprintf("%s/batches/%s/log?from=0&size=200", baseURL, batchID), nil)
			return batchID, string(logBytes), fmt.Errorf("livy batch %s terminated with state %q", batchID, stateResp.State)
		}

		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			killCtx, killCancel := context.WithTimeout(context.Background(), 5*time.Second)
			_, _, _ = doJSON(killCtx, http.MethodDelete, fmt.Sprintf("%s/batches/%s", baseURL, batchID), nil)
			killCancel()
			return batchID, "", ctx.Err()
		case <-timer.C:
		}
	}
}

func (e *Executor) runYARNApplication(
	ctx context.Context,
	elem HadoopJobElement,
	baseURL string,
	pollInterval time.Duration,
	doJSON func(context.Context, string, string, []byte) (int, []byte, error),
) (string, string, error) {
	rawPayload := strings.TrimSpace(e.registry.InterpolateVars(elem.Payload))
	var appSubmission map[string]any
	if err := json.Unmarshal([]byte(rawPayload), &appSubmission); err != nil {
		return "", "", fmt.Errorf("yarn invalid JSON submission payload: %w", err)
	}

	appID, _ := appSubmission["application-id"].(string)
	if strings.TrimSpace(appID) == "" {
		st, newAppBytes, err := doJSON(ctx, http.MethodPost, baseURL+"/ws/v1/cluster/apps/new-application", []byte("{}"))
		if err != nil {
			return "", "", fmt.Errorf("yarn new-application error: %w", err)
		}
		if st < 200 || st >= 300 {
			return "", string(newAppBytes), fmt.Errorf("yarn new-application HTTP %d: %s", st, strings.TrimSpace(string(newAppBytes)))
		}
		var newApp struct {
			ApplicationID string `json:"application-id"`
		}
		if err := json.Unmarshal(newAppBytes, &newApp); err != nil || newApp.ApplicationID == "" {
			return "", string(newAppBytes), fmt.Errorf("yarn new-application response missing application-id")
		}
		appID = newApp.ApplicationID
		appSubmission["application-id"] = appID
	}
	if q := strings.TrimSpace(e.registry.InterpolateVars(elem.Queue)); q != "" {
		if _, exists := appSubmission["queue"]; !exists {
			appSubmission["queue"] = q
		}
	}
	if name := strings.TrimSpace(e.registry.InterpolateVars(elem.JobName)); name != "" {
		if _, exists := appSubmission["application-name"]; !exists {
			appSubmission["application-name"] = name
		}
	}

	submitBytes, err := json.Marshal(appSubmission)
	if err != nil {
		return appID, "", fmt.Errorf("yarn marshal submission error: %w", err)
	}
	st, respBytes, err := doJSON(ctx, http.MethodPost, baseURL+"/ws/v1/cluster/apps", submitBytes)
	if err != nil {
		return appID, "", fmt.Errorf("yarn submit error: %w", err)
	}
	if st < 200 || st >= 300 {
		return appID, string(respBytes), fmt.Errorf("yarn submit HTTP %d: %s", st, strings.TrimSpace(string(respBytes)))
	}
	if !elem.Wait {
		return appID, string(respBytes), nil
	}

	killYARN := func() {
		killCtx, killCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer killCancel()
		_, _, _ = doJSON(killCtx, http.MethodPut, fmt.Sprintf("%s/ws/v1/cluster/apps/%s/state", baseURL, appID), []byte(`{"state":"KILLED"}`))
	}

	for {
		pSt, pBytes, pErr := doJSON(ctx, http.MethodGet, fmt.Sprintf("%s/ws/v1/cluster/apps/%s", baseURL, appID), nil)
		if pErr != nil {
			if ctx.Err() != nil {
				killYARN()
				return appID, "", ctx.Err()
			}
			return appID, "", fmt.Errorf("yarn status poll error: %w", pErr)
		}
		if pSt < 200 || pSt >= 300 {
			return appID, string(pBytes), fmt.Errorf("yarn status HTTP %d: %s", pSt, strings.TrimSpace(string(pBytes)))
		}
		var statusResp struct {
			App struct {
				State       string `json:"state"`
				FinalStatus string `json:"finalStatus"`
				Diagnostics string `json:"diagnostics"`
			} `json:"app"`
		}
		if err := json.Unmarshal(pBytes, &statusResp); err != nil {
			return appID, string(pBytes), fmt.Errorf("yarn decode status: %w", err)
		}
		switch strings.ToUpper(strings.TrimSpace(statusResp.App.State)) {
		case "FINISHED":
			if strings.EqualFold(statusResp.App.FinalStatus, "SUCCEEDED") {
				return appID, string(pBytes), nil
			}
			return appID, string(pBytes), fmt.Errorf("yarn application %s finished with finalStatus=%q: %s", appID, statusResp.App.FinalStatus, statusResp.App.Diagnostics)
		case "FAILED", "KILLED":
			return appID, string(pBytes), fmt.Errorf("yarn application %s terminated with state=%q: %s", appID, statusResp.App.State, statusResp.App.Diagnostics)
		}

		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			killYARN()
			return appID, "", ctx.Err()
		case <-timer.C:
		}
	}
}
