package headers
import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/assert"
)

func TestHeaderParse(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n")
	n, _, err := headers.Parse(data)
	headers.Parse(data);
	headers.Parse([]byte("Hmmm: pipipoopoo\r\n"));
	_, done, _ := headers.Parse([]byte("\r\n"));
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069,localhost:42069", headers.Get("Host"))
	assert.Equal(t, "pipipoopoo", headers.Get("hMMM"))
	assert.Equal(t, 23, n)
	assert.True(t, done)
	
	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}

