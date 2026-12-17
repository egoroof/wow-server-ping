package wow

import (
	"bytes"
	"fmt"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/egoroof/wow-server-ping/pkg/srp6"
)

// based on https://wowdev.wiki/Login_Packet

type wowClient struct {
	address string
	conn    net.Conn
	timeout time.Duration

	username string
	password string

	serverPublicKey []byte
	salt            []byte
	securityFlag    byte

	clientPublicKey  []byte
	clientPrivateKey []byte
	clientSessionKey []byte
	clientProof      []byte

	realms []Realm
}

func NewWowClient(
	address, username, password string,
	timeout time.Duration,
) *wowClient {
	return &wowClient{
		address:  address,
		username: username,
		password: password,
		timeout:  timeout,
	}
}

func (w *wowClient) Login() error {
	conn, err := net.DialTimeout("tcp", w.address, w.timeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	w.conn = conn

	err = w.writeAuthLogonChallengeClient()
	if err != nil {
		return fmt.Errorf("writeAuthLogonChallengeClient error: %w", err)
	}

	err = w.readAuthLogonChallengeServer()
	if err != nil {
		return fmt.Errorf("readAuthLogonChallengeServer error: %w", err)
	}

	authenticator := ""
	if w.securityFlag == 4 {
		fmt.Print("Enter authenticator code: ")
		_, err := fmt.Scanln(&authenticator)
		if err != nil {
			return err
		}
	}

	err = w.writeAuthLogonProofClient(authenticator)
	if err != nil {
		return fmt.Errorf("writeAuthLogonProofClient error: %w", err)
	}

	// todo warmane can send AuthLogonChallenge with 2fa requirement at this point
	err = w.readAuthLogonProofServer()
	if err != nil {
		return fmt.Errorf("readAuthLogonProofServer error: %w", err)
	}

	err = w.writeRealmListClient()
	if err != nil {
		return fmt.Errorf("writeRealmListClient error: %w", err)
	}

	err = w.readRealmListServer()
	if err != nil {
		return fmt.Errorf("readRealmListServer error: %w", err)
	}

	return nil
}

func (w *wowClient) GetRealmList() []Realm {
	return w.realms
}

func (w *wowClient) write(chunk []byte) error {
	w.conn.SetWriteDeadline(time.Now().Add(w.timeout))
	_, err := w.conn.Write(chunk)
	return err
}

func (w *wowClient) writeAuthLogonChallengeClient() error {
	cmd := []byte{
		0x0,                             // Opcode CMD_AUTH_LOGON_CHALLENGE
		0x8,                             // Protocol version
		byte(30 + len(w.username)), 0x0, // LE Size
		0x57, 0x6f, 0x57, 0x0, // BE Game name: WoW\0
		0x3, 0x3, 0x5, // Version: 335
		0x34, 0x30, // LE Build: 12340
		0x36, 0x38, 0x78, 0x0, // LE Platform: \0x86
		0x6e, 0x69, 0x57, 0x0, // LE OS: \0Win
		0x55, 0x52, 0x75, 0x72, // LE Locale: ruRU
		0xe0, 0x1, 0x0, 0x0, // LE worldregion_bias: 480
		0x7f, 0x0, 0x0, 0x1, // BE Client IP: 127.0.0.1
		byte(len(w.username)), // Username byte size
	}
	cmd = append(cmd, strings.ToUpper(w.username)...)

	return w.write(cmd)
}

func (w *wowClient) writeAuthLogonProofClient(authenticator string) error {
	cmd := []byte{
		0x1, // Opcode CMD_AUTH_LOGON_PROOF
	}
	cmd = append(cmd, w.clientPublicKey...)
	cmd = append(cmd, w.clientProof...)
	// crc_hash (20 bytes) + num_keys
	cmd = append(cmd, make([]byte, 21)...)
	cmd = append(cmd, w.securityFlag)

	if w.securityFlag == 4 {
		cmd = append(cmd, byte(len(authenticator)))
		cmd = append(cmd, authenticator...)
	}

	return w.write(cmd)
}

func (w *wowClient) writeRealmListClient() error {
	cmd := []byte{0x10, 0, 0, 0, 0}
	return w.write(cmd)
}

func (w *wowClient) read(size int) ([]byte, error) {
	buf := make([]byte, size)
	w.conn.SetReadDeadline(time.Now().Add(w.timeout))
	bytesRead, err := w.conn.Read(buf)
	if err != nil {
		return buf, err
	}

	if bytesRead >= size {
		return buf, fmt.Errorf("body too big")
	}

	return buf, nil
}

func (w *wowClient) readAuthLogonChallengeServer() error {
	buf, err := w.read(256)
	if err != nil {
		return err
	}

	opcode := buf[0]
	cursor := 1

	protocolVersion := buf[cursor]
	cursor++

	if opcode != 0 {
		return fmt.Errorf("invalid opcode %v", opcode)
	}
	if protocolVersion != 0 {
		return fmt.Errorf("invalid protocol version %v", protocolVersion)
	}

	result := buf[cursor]
	cursor++
	if result != 0 {
		if errMsg, ok := loginResultMessage[result]; ok {
			return fmt.Errorf("%w: %v", ErrLoginFailed, errMsg)
		} else {
			return fmt.Errorf("%w: unknown error %v", ErrLoginFailed, result)
		}
	}

	w.serverPublicKey = buf[cursor : cursor+32]
	cursor += 32

	generatorLen := buf[cursor]
	cursor += 1

	if generatorLen != 1 {
		return fmt.Errorf("invalid generatorLen")
	}

	generator := buf[cursor]
	cursor += 1

	if generator != 7 {
		return fmt.Errorf("invalid generator")
	}

	largeSafePrimeLen := buf[cursor]
	cursor += 1

	if largeSafePrimeLen != 32 {
		return fmt.Errorf("invalid largeSafePrimeLen")
	}

	largeSafePrime := buf[cursor : cursor+32]
	cursor += 32

	if !bytes.Equal(largeSafePrime, srp6.LargeSafePrime) {
		return fmt.Errorf("invalid largeSafePrime")
	}

	w.salt = buf[cursor : cursor+32]
	cursor += 32

	cursor += 16 // crc_salt

	w.securityFlag = buf[cursor]
	cursor++

	if w.securityFlag != 0 && w.securityFlag != 4 {
		return fmt.Errorf("2fa type AUTHENTICATOR supported only")
	}

	w.clientPrivateKey = srp6.ClientPrivateKey()
	w.clientPublicKey = srp6.ClientPublicKey(w.clientPrivateKey)
	w.clientSessionKey = srp6.ClientSessionKey(
		w.username, w.password, w.salt, w.clientPublicKey, w.clientPrivateKey, w.serverPublicKey,
	)
	w.clientProof = srp6.ClientProof(
		w.username, w.salt, w.clientPublicKey, w.serverPublicKey, w.clientSessionKey,
	)

	return nil
}

func (w *wowClient) readAuthLogonProofServer() error {
	buf, err := w.read(256)
	if err != nil {
		return err
	}

	opcode := buf[0]
	cursor := 1
	if opcode != 1 {
		return fmt.Errorf("invalid opcode %v", opcode)
	}

	result := buf[cursor]
	cursor++
	if result != 0 {
		if errMsg, ok := loginResultMessage[result]; ok {
			return fmt.Errorf("%w: %v", ErrLoginFailed, errMsg)
		} else {
			return fmt.Errorf("%w: unknown error %v", ErrLoginFailed, result)
		}
	}
	return nil
}

func (w *wowClient) readRealmListServer() error {
	buf, err := w.read(4096)
	if err != nil {
		return err
	}

	opcode := buf[0]
	cursor := 1

	if opcode != 0x10 {
		return fmt.Errorf("invalid opcode %v", opcode)
	}

	// size (x2), padding (x4)
	cursor += 6 // size

	numRealms := buf[cursor]
	cursor += 2 // 255 realms should be enough? skip second byte

	w.realms = make([]Realm, 0, numRealms)

	for range numRealms {
		// realmType, locked, flag
		cursor += 3

		var name strings.Builder
		char := buf[cursor]
		cursor++
		for char != 0 {
			name.WriteByte(char)
			char = buf[cursor]
			cursor++
		}

		var address strings.Builder
		char = buf[cursor]
		cursor++
		for char != 0 {
			address.WriteByte(char)
			char = buf[cursor]
			cursor++
		}

		// population (x4), numChars, category, realmId
		cursor += 7

		w.realms = append(w.realms, Realm{
			Name:    name.String(),
			Address: address.String(),
		})
	}

	slices.SortFunc(w.realms, func(a, b Realm) int {
		return strings.Compare(a.Name, b.Name)
	})

	return nil
}
