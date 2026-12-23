package server

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"

	"accura3700-simulator/device"
)

const (
	mbapHeaderLen = 7 // Transaction ID(2) + Protocol ID(2) + Length(2) + Unit ID(1)

	fcReadHoldingRegisters = 0x03
	fcWriteSingleRegister  = 0x06
)

// HandleConnection processes Modbus TCP frames on a single connection
func HandleConnection(conn net.Conn, dev *device.Device) {
	defer conn.Close()

	buf := make([]byte, 256)

	for {
		// Read MBAP header
		if _, err := io.ReadFull(conn, buf[:mbapHeaderLen]); err != nil {
			return
		}

		txID := binary.BigEndian.Uint16(buf[0:2])
		// protoID := binary.BigEndian.Uint16(buf[2:4]) // always 0 for Modbus TCP
		pduLen := binary.BigEndian.Uint16(buf[4:6])
		unitID := buf[6]

		// Read PDU body (pduLen includes unit ID byte, already read)
		bodyLen := int(pduLen) - 1
		if bodyLen <= 0 || bodyLen > len(buf) {
			return
		}
		if _, err := io.ReadFull(conn, buf[:bodyLen]); err != nil {
			return
		}

		fc := buf[0]
		resp := processRequest(fc, buf[1:bodyLen], dev)
		if resp == nil {
			// send exception response
			sendException(conn, txID, unitID, fc, 0x01)
			continue
		}

		sendResponse(conn, txID, unitID, fc, resp)
	}
}

// processRequest dispatches to FC-specific handler
func processRequest(fc byte, data []byte, dev *device.Device) []byte {
	switch fc {
	case fcReadHoldingRegisters:
		return handleReadHolding(data, dev)
	case fcWriteSingleRegister:
		return handleWriteSingle(data, dev)
	default:
		return nil
	}
}

// handleReadHolding handles FC 0x03 Read Holding Registers
// Request data: StartAddr(2) + Quantity(2)
// Response: ByteCount(1) + RegisterValues(N*2)
func handleReadHolding(data []byte, dev *device.Device) []byte {
	if len(data) < 4 {
		return nil
	}

	startAddr := binary.BigEndian.Uint16(data[0:2])
	quantity := binary.BigEndian.Uint16(data[2:4])

	if quantity == 0 || quantity > 125 {
		return nil
	}

	values := dev.ReadRegisters(startAddr, quantity)

	resp := make([]byte, 1+int(quantity)*2)
	resp[0] = byte(quantity * 2) // byte count
	for i, v := range values {
		binary.BigEndian.PutUint16(resp[1+i*2:], v)
	}
	return resp
}

// handleWriteSingle handles FC 0x06 Write Single Register
// Request data: Address(2) + Value(2)
// Response: echo of Address(2) + Value(2)
func handleWriteSingle(data []byte, dev *device.Device) []byte {
	if len(data) < 4 {
		return nil
	}

	addr := binary.BigEndian.Uint16(data[0:2])
	value := binary.BigEndian.Uint16(data[2:4])

	dev.WriteSingleRegister(addr, value)

	// echo back
	resp := make([]byte, 4)
	copy(resp, data[:4])
	return resp
}

// sendResponse writes a Modbus TCP response frame
func sendResponse(conn net.Conn, txID uint16, unitID byte, fc byte, payload []byte) {
	frame := make([]byte, mbapHeaderLen+1+len(payload))
	binary.BigEndian.PutUint16(frame[0:2], txID)
	binary.BigEndian.PutUint16(frame[2:4], 0) // protocol ID
	binary.BigEndian.PutUint16(frame[4:6], uint16(2+len(payload)))
	frame[6] = unitID
	frame[7] = fc
	copy(frame[8:], payload)
	conn.Write(frame)
}

// sendException writes a Modbus exception response
func sendException(conn net.Conn, txID uint16, unitID byte, fc byte, exCode byte) {
	frame := make([]byte, mbapHeaderLen+2)
	binary.BigEndian.PutUint16(frame[0:2], txID)
	binary.BigEndian.PutUint16(frame[2:4], 0)
	binary.BigEndian.PutUint16(frame[4:6], 3) // length: unitID + errFC + exCode
	frame[6] = unitID
	frame[7] = fc | 0x80
	frame[8] = exCode
	conn.Write(frame)
}

// FormatAddr returns human-readable address string
func FormatAddr(port int) string {
	return fmt.Sprintf(":%d", port)
}
