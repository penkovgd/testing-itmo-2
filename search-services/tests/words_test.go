package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	wordspb "yadro.com/course/proto/words"
)

const wordsAddress = "localhost:28081"

type GrpcClient struct {
	client wordspb.WordsClient
	conn   *grpc.ClientConn
}

func (s *GrpcClient) Setup(t *testing.T, address string) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)

	s.conn = conn
	s.client = wordspb.NewWordsClient(conn)
}

func (s *GrpcClient) Teardown() {
	if s.conn != nil {
		s.conn.Close()
	}
}

func TestWordsGRPC(t *testing.T) {
	var c GrpcClient
	c.Setup(t, wordsAddress)
	defer c.Teardown()

	testCases := []struct {
		desc     string
		given    string
		expected []string
	}{
		{
			desc:     "simple",
			given:    "simple",
			expected: []string{"simpl"},
		},
		{
			desc:     "followers",
			given:    "I follow followers",
			expected: []string{"follow"},
		},
		{
			desc:     "punctuation",
			given:    "I shouted: 'give me your car!!!",
			expected: []string{"shout", "give", "car"},
		},
		{
			desc:     "stop words only",
			given:    "I and you or me or them, who will?",
			expected: []string{},
		},
		{
			desc:     "weird",
			given:    "Moscow!123'check-it'or   123, man,that,difficult:heck",
			expected: []string{"moscow", "check", "123", "man", "difficult", "heck"},
		},
		{
			desc:     "large",
			given:    strings.Repeat("1234", 1<<10),
			expected: []string{strings.Repeat("1234", 1<<10)},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			req := &wordspb.WordsRequest{Phrase: tc.given}
			reply, err := c.client.Norm(ctx, req)

			require.NoError(t, err)
			require.ElementsMatch(t, tc.expected, reply.Words)
		})
	}
}

func TestWordsGRPC_PhraseTooLarge(t *testing.T) {
	var c GrpcClient
	c.Setup(t, wordsAddress)
	defer c.Teardown()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := &wordspb.WordsRequest{Phrase: "0" + strings.Repeat("1234", 20000)}
	_, err := c.client.Norm(ctx, req)

	require.Error(t, err)

	st := status.Code(err)
	require.Equal(t, codes.ResourceExhausted, st)
}

func TestWordsGRPC_EmptyPhrase(t *testing.T) {
	var c GrpcClient
	c.Setup(t, wordsAddress)
	defer c.Teardown()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := &wordspb.WordsRequest{Phrase: ""}
	reply, err := c.client.Norm(ctx, req)

	require.NoError(t, err)
	require.Empty(t, reply.Words)
}
