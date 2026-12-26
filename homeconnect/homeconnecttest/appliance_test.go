package homeconnecttest_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/duncanite/go-bosch/homeconnect"
	"github.com/duncanite/go-bosch/homeconnect/homeconnecttest"
	"github.com/duncanite/go-bosch/internal/aeschain"
)

// wait bounds what a test waits for.
const wait = 20 * time.Second

// TestOpening: the first message a client reads opens its session,
// whatever the appliance tells its clients while the client connects.
func TestOpening(t *testing.T) {
	t.Parallel()

	psk, err := base64.RawURLEncoding.DecodeString(homeconnecttest.Key)
	if err != nil {
		t.Fatal(err)
	}

	vector, err := base64.RawURLEncoding.DecodeString(homeconnecttest.Vector)
	if err != nil {
		t.Fatal(err)
	}

	fake := homeconnecttest.New()
	t.Cleanup(fake.Close)

	ctx, cancel := context.WithTimeout(t.Context(), wait)
	defer cancel()

	changing, settle := context.WithCancel(ctx)
	settled := make(chan struct{})

	go func() {
		defer close(settled)

		for progress := 0; changing.Err() == nil; progress++ {
			fake.Set(homeconnecttest.Progress, progress)
		}
	}()

	defer func() {
		settle()
		<-settled
	}()

	const sessions = 200

	for range sessions {
		conn, response, dialErr := websocket.DefaultDialer.DialContext(ctx, "ws://"+fake.Addr()+"/homeconnect", nil)
		if dialErr != nil {
			t.Fatal(dialErr)
		}

		_ = response.Body.Close()
		_ = conn.SetReadDeadline(time.Now().Add(wait))

		_, frame, readErr := conn.ReadMessage()
		_ = conn.Close()

		if readErr != nil {
			t.Fatal(readErr)
		}

		open, chainErr := aeschain.Opener(psk, vector, aeschain.FromAppliance)
		if chainErr != nil {
			t.Fatal(chainErr)
		}

		text, openErr := open.Open(frame)
		if openErr != nil {
			t.Fatal(openErr)
		}

		var first homeconnect.Message
		if err = json.Unmarshal(text, &first); err != nil {
			t.Fatal(err)
		}

		if first.Resource != "/ei/initialValues" || first.Action != homeconnect.Post {
			t.Fatalf(
				"the first message is %s %s, want %s /ei/initialValues",
				first.Action,
				first.Resource,
				homeconnect.Post,
			)
		}
	}
}
