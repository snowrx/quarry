package main

import "io"

type Stream interface {
	io.Reader
	io.Writer

	CloseWrite() error
	Close() error
}

type Listener interface {
	Accept() (Stream, error)
	Close() error
}

type Dialer interface {
	Dial() (Stream, error)
}

// Stream.Close()
//     ├─ TCPStream.Close()   → TCPConn.CloseWrite()
//     └─ QUICStream.Close()  → QUICStream.Close()

// Stream.Destroy()
//     ├─ TCPStream.Destroy() → TCPConn.Close()
//     └─ QUICStream.Destroy()→ CancelRead() + CancelWrite()
