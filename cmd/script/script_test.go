package script

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/vultr/govultr/v3"

	"github.com/vultr/vultr-cli/v3/pkg/cli"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestScriptIsEncoded(t *testing.T) {
	const response = `{"startup_script":{"id":"cb676a46-66fd-4dfb-b839-443f2e6c0b60"}}`

	for _, name := range []string{"create", "update"} {
		t.Run(name, func(t *testing.T) {
			var got govultr.StartupScriptReq

			base := cli.NewCLIBase("test")
			base.Args = []string{"cb676a46-66fd-4dfb-b839-443f2e6c0b60"}
			base.Client = govultr.NewClient(&http.Client{
				Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
						return nil, err
					}
					return &http.Response{
						StatusCode:    http.StatusOK,
						Header:        http.Header{"Content-Type": {"application/json"}},
						ContentLength: int64(len(response)),
						Body:          io.NopCloser(strings.NewReader(response)),
					}, nil
				}),
			})

			cmd, _, err := NewCmdScript(base).Find([]string{name})
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.ParseFlags([]string{"--name=example", "--script=echo hello", "--type=boot"}); err != nil {
				t.Fatal(err)
			}
			if err := cmd.RunE(cmd, base.Args); err != nil {
				t.Fatal(err)
			}

			want := govultr.StartupScriptReq{Name: "example", Script: "ZWNobyBoZWxsbw==", Type: "boot"}
			if got != want {
				t.Errorf("request = %+v, want %+v", got, want)
			}
		})
	}
}
