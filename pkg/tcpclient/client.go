package tcpclient

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const connectTimeout = 15 * time.Second

// Client is an unframed TCP terminal stream. It does not negotiate Telnet or
// provide encryption; use it for raw console servers and known TCP endpoints.
type Client struct {
	conn  net.Conn
	close sync.Once
}

func Connect(host string, port uint16) (*Client, error) {
	if host == "" || strings.ContainsAny(host, " \t\r\n/\\") || port == 0 {
		return nil, errors.New("valid TCP host and port are required")
	}
	address := net.JoinHostPort(host, strconv.Itoa(int(port)))
	conn, err := (&net.Dialer{Timeout: connectTimeout}).Dial("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("connect to raw TCP endpoint %s: %w", address, err)
	}
	return &Client{conn: conn}, nil
}

func (c *Client) Input() io.WriteCloser  { return c.conn }
func (c *Client) Output() io.Reader      { return c.conn }
func (c *Client) Resize(uint, uint) error { return nil }

func (c *Client) Close() error {
	var err error
	c.close.Do(func() { err = c.conn.Close() })
	return err
}
