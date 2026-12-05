package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestMenuExit(t *testing.T) {
	var output bytes.Buffer
	if err := Run(nil, strings.NewReader("0\n"), &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "WebRTC transfer experiments") {
		t.Fatal("interactive menu was not written to the supplied output")
	}
}
