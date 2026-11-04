package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSenderReparent(t *testing.T) {
	codec := &Codec{Name: CodecPCMA, ClockRate: 8000}
	first := NewReceiver(nil, codec)
	second := NewReceiver(nil, codec)

	sender := NewSender(nil, codec)
	sender.HandleRTP(first)
	sender.HandleRTP(second)

	require.Empty(t, first.Senders())
	require.NotEmpty(t, second.Senders())

	// closing the old source must not detach the sender from the new one
	first.Close()
	require.NotEmpty(t, second.Senders())
	require.Equal(t, &second.Node, sender.parent)

	second.Close()
	require.Empty(t, second.Senders())
}
