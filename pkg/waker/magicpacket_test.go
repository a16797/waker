package waker

import (
	"bytes"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMagicPacketContents(t *testing.T) {
	mac := []byte{0x00, 0xA0, 0xC9, 0x14, 0xC8, 0x29}

	for _, password := range [][]byte{nil, {1, 2, 3, 4}, {1, 2, 3, 4, 5, 6}} {
		packet, err := NewMagicPacketWithPassword("00:a0:c9:14:c8:29", password)
		require.NoError(t, err)

		expected := bytes.Repeat([]byte{0xFF}, 6)
		expected = append(expected, bytes.Repeat(mac, 16)...)
		expected = append(expected, password...)

		assert.Len(t, packet.body, 102+len(password))
		assert.Equal(t, expected, packet.body)
		assert.Equal(t, net.HardwareAddr(mac), packet.address)
	}
}

func TestMagicPacketInvalid(t *testing.T) {
	_, err := NewMagicPacket("")
	assert.Error(t, err)
	_, err = NewMagicPacket("00:00:00:00:00")
	assert.Error(t, err)
	_, err = NewMagicPacketWithPassword("00:00:00:00:00:00", []byte{1, 2, 3})
	assert.Error(t, err)
}

func TestSendToDelivers(t *testing.T) {
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer conn.Close()

	packet, err := NewMagicPacket("00:a0:c9:14:c8:29")
	require.NoError(t, err)
	require.NoError(t, packet.SendTo(conn.LocalAddr().String()))

	buf := make([]byte, 256)
	n, _, err := conn.ReadFrom(buf)
	require.NoError(t, err)
	assert.Equal(t, packet.body, buf[:n])
}
