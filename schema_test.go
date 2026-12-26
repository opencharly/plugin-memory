package memory

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestMemoryHasASize(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#MemoryType.key":   {`"ram"`: true, `"shm"`: true, `"swap"`: false},
		"#MemoryType.need":  {`{"size":"8G"}`: true, `{}`: false, `{"size":"much"}`: false, `{"count":4}`: false},
		"#MemoryType.use":   {`{"size":"512M"}`: true, `{"default":"1G"}`: false},
		"#MemoryType.lease": {`true`: true, `false`: false},
	})
}
