package tests

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

const address = "http://localhost:28080"

var client = http.Client{}

type PingReply struct {
	Replies map[string]string `json:"replies"`
}

func TestPing(t *testing.T) {
	resp, err := client.Get(address + "/api/ping")
	require.NoError(t, err, "cannot ping")
	defer resp.Body.Close()
	require.Equal(t, resp.StatusCode, http.StatusOK)

	var reply PingReply
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&reply))
	require.Equal(t, "ok", reply.Replies["words"], "words not ok")
	require.Equal(t, "ok", reply.Replies["update"], "update not ok")
	require.Equal(t, "ok", reply.Replies["search"], "search not ok")
}
