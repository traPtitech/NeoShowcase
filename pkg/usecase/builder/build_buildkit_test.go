package builder

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWriteBuildCommand(t *testing.T) {
	var dockerfile strings.Builder
	writeBuildCommand(&dockerfile, map[string]string{"SECOND": "secret value", "FIRST": ""})
	require.Equal(t, "RUN --mount=type=secret,id=FIRST,env=FIRST,required=true --mount=type=secret,id=SECOND,env=SECOND,required=true ./"+buildScriptName+"\n", dockerfile.String())
	require.NotContains(t, dockerfile.String(), "secret value")
}

func TestSecretScannerAcrossWrites(t *testing.T) {
	scanner := &secretScanner{secrets: map[string][]byte{"TOKEN": []byte("secret-value")}}
	_, err := scanner.Write([]byte("prefix secret-"))
	require.NoError(t, err)
	require.Empty(t, scanner.found)
	_, err = scanner.Write([]byte("value suffix"))
	require.NoError(t, err)
	require.Equal(t, []string{"TOKEN"}, scanner.found)
}
