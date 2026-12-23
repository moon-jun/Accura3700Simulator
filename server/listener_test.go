package server

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"strconv"
	"testing"
	"time"

	"accura3700-simulator/device"
)

func TestConnectionsCanUseIndependentFaultStreams(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	listener := NewListener(0, 2, func(_ context.Context, sessionID int) *device.Device {
		dev := device.NewDevice(10)
		firstDate := uint16(100 + sessionID*10)
		dev.Store().Add(device.FaultRecord{Date: firstDate})
		dev.Store().Add(device.FaultRecord{Date: firstDate + 1})
		return dev
	})
	if err := listener.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		listener.Shutdown()
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	clientA := dialTestClient(t, port)
	defer clientA.Close()
	clientB := dialTestClient(t, port)
	defer clientB.Close()

	firstA := readTestRegisters(t, clientA, 1, 62301, 11)
	firstB := readTestRegisters(t, clientB, 2, 62301, 11)
	if firstA[3] == firstB[3] {
		t.Fatalf("connections received the same session stream: date=%d", firstA[3])
	}

	writeTestRegister(t, clientA, 3, 62303, 1)
	secondA := readTestRegisters(t, clientA, 4, 62301, 11)
	secondB := readTestRegisters(t, clientB, 5, 62301, 11)

	if secondA[0] != 1 || secondA[3] != firstA[3]+1 {
		t.Fatalf("client A did not advance independently: index=%d date=%d", secondA[0], secondA[3])
	}
	if secondB[0] != 0 || secondB[3] != firstB[3] {
		t.Fatalf("client B was changed by client A ACK: index=%d date=%d", secondB[0], secondB[3])
	}
}

func dialTestClient(t *testing.T, port int) net.Conn {
	t.Helper()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

func readTestRegisters(t *testing.T, conn net.Conn, txID, address, count uint16) []uint16 {
	t.Helper()
	request := testFrame(txID, fcReadHoldingRegisters, address, count)
	response := exchangeTestFrame(t, conn, request)
	if response[7] != fcReadHoldingRegisters || int(response[8]) != int(count)*2 {
		t.Fatalf("invalid read response: %v", response)
	}

	values := make([]uint16, count)
	for i := range values {
		values[i] = binary.BigEndian.Uint16(response[9+i*2:])
	}
	return values
}

func writeTestRegister(t *testing.T, conn net.Conn, txID, address, value uint16) {
	t.Helper()
	request := testFrame(txID, fcWriteSingleRegister, address, value)
	response := exchangeTestFrame(t, conn, request)
	if response[7] != fcWriteSingleRegister || binary.BigEndian.Uint16(response[8:10]) != address {
		t.Fatalf("invalid write response: %v", response)
	}
}

func testFrame(txID uint16, function byte, first, second uint16) []byte {
	frame := make([]byte, 12)
	binary.BigEndian.PutUint16(frame[0:2], txID)
	binary.BigEndian.PutUint16(frame[4:6], 6)
	frame[6] = 1
	frame[7] = function
	binary.BigEndian.PutUint16(frame[8:10], first)
	binary.BigEndian.PutUint16(frame[10:12], second)
	return frame
}

func exchangeTestFrame(t *testing.T, conn net.Conn, request []byte) []byte {
	t.Helper()
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(request); err != nil {
		t.Fatal(err)
	}

	header := make([]byte, 7)
	if _, err := io.ReadFull(conn, header); err != nil {
		t.Fatal(err)
	}
	body := make([]byte, int(binary.BigEndian.Uint16(header[4:6]))-1)
	if _, err := io.ReadFull(conn, body); err != nil {
		t.Fatal(err)
	}
	return append(header, body...)
}
