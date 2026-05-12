package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var (
	gottyCmd *exec.Cmd
	mu       sync.Mutex
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
)

func startGotty() error {
	mu.Lock()
	defer mu.Unlock()
	if gottyCmd != nil {
		return nil
	}
	cmd := exec.Command("gotty",
		"--permit-write",
		"--port", "8081",
		"--address", "127.0.0.1",
		"bash",
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	gottyCmd = cmd
	fmt.Println("gotty started on 127.0.0.1:8081")
	return nil
}

func stopGotty() {
	mu.Lock()
	defer mu.Unlock()
	if gottyCmd == nil {
		return
	}
	gottyCmd.Process.Kill()
	gottyCmd.Wait()
	gottyCmd = nil
	fmt.Println("gotty stopped")
}

func isRunning() bool {
	mu.Lock()
	defer mu.Unlock()
	return gottyCmd != nil
}

func proxyWebSocket(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/tty")
	if path == "" {
		path = "/"
	}
	targetURL := "ws://127.0.0.1:8081" + path
	if r.URL.RawQuery != "" {
		targetURL += "?" + r.URL.RawQuery
	}
	reqSubprotocols := websocket.Subprotocols(r)
	header := http.Header{}
	header.Set("Origin", "http://127.0.0.1:8081")
	if len(reqSubprotocols) > 0 {
		header["Sec-WebSocket-Protocol"] = reqSubprotocols
	}
	backendConn, backendResp, err := websocket.DefaultDialer.Dial(targetURL, header)
	if err != nil {
		http.Error(w, "failed to connect to gotty ws", http.StatusBadGateway)
		return
	}
	defer backendConn.Close()
	var respHeader http.Header
	if backendResp != nil && backendResp.Header.Get("Sec-WebSocket-Protocol") != "" {
		respHeader = http.Header{"Sec-WebSocket-Protocol": {backendResp.Header.Get("Sec-WebSocket-Protocol")}}
	}
	clientConn, err := upgrader.Upgrade(w, r, respHeader)
	if err != nil {
		return
	}
	defer clientConn.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			mt, msg, err := clientConn.ReadMessage()
			if err != nil {
				break
			}
			if err := backendConn.WriteMessage(mt, msg); err != nil {
				break
			}
		}
	}()
	go func() {
		for {
			mt, msg, err := backendConn.ReadMessage()
			if err != nil {
				break
			}
			if err := clientConn.WriteMessage(mt, msg); err != nil {
				break
			}
		}
	}()
	<-done
}

func main() {
	gottyURL, _ := url.Parse("http://127.0.0.1:8081")
	proxy := httputil.NewSingleHostReverseProxy(gottyURL)
	proxy.ModifyResponse = func(r *http.Response) error {
		r.Header.Del("X-Frame-Options")
		return nil
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		TerminalPage().Render(r.Context(), w)
	})
	http.HandleFunc("/tty/start", func(w http.ResponseWriter, r *http.Request) {
		if err := startGotty(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		time.Sleep(1 * time.Second)
		fmt.Fprint(w, "ok")
	})
	http.HandleFunc("/tty/stop", func(w http.ResponseWriter, r *http.Request) {
		stopGotty()
		fmt.Fprint(w, "ok")
	})
	http.HandleFunc("/tty/status", func(w http.ResponseWriter, r *http.Request) {
		if isRunning() {
			fmt.Fprint(w, "running")
		} else {
			fmt.Fprint(w, "stopped")
		}
	})
	http.HandleFunc("/tty/", func(w http.ResponseWriter, r *http.Request) {
		if !isRunning() {
			http.Error(w, "gotty not running", http.StatusServiceUnavailable)
			return
		}
		if strings.ToLower(r.Header.Get("Upgrade")) == "websocket" {
			proxyWebSocket(w, r)
			return
		}
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/tty")
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
		proxy.ServeHTTP(w, r)
	})
	fmt.Println("server listening on :8080")
	http.ListenAndServe(":8080", nil)
}
