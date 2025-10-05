package exchange

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"marketflow/internal/core/model"
	"net"
	"strconv"
	"time"
)

// ExchangeSource implements the market data source port for a live exchange
type ExchangeSource struct {
	Name      string
	host      string
	port      int
	conn      net.Conn
	outChan   chan *model.PriceUpdate
	connected bool
}

// NewExchangeSource creates a new exchange data source
func NewExchangeSource(name, host string, port int, out chan *model.PriceUpdate) *ExchangeSource {
	return &ExchangeSource{
		Name:    name,
		host:    host,
		port:    port,
		outChan: out,
	}
}

// Connect establishes a connection to the market data source
func (e *ExchangeSource) Connect(ctx context.Context) error {
	addr := net.JoinHostPort(e.host, strconv.Itoa(e.port))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	e.conn = conn
	e.connected = true
	go e.startReading(ctx)
	return nil
}

// Disconnect closes the connection to the market data source
func (e *ExchangeSource) Disconnect(ctx context.Context) error {
	// Implementation omitted per request
	return nil
}

// GetStatus returns the connection status of the market data source
func (e *ExchangeSource) GetStatus(ctx context.Context) (*model.ExchangeStatus, error) {
	status := &model.ExchangeStatus{
		Name:      e.Name,
		Connected: e.connected,
		Port:      e.port,
	}
	return status, nil
}

// Subscribe sets up a channel to receive price updates
func (e *ExchangeSource) Subscribe(ctx context.Context) (<-chan *model.PriceUpdate, error) {
	addr := net.JoinHostPort(e.host, strconv.Itoa(e.port))
	conn, err := net.Dial("tcp", addr) // подключение к источнику данных
	if err != nil {
		return nil, err
	}
	out := make(chan *model.PriceUpdate)

	go func() {

		defer conn.Close()
		defer close(out)

		reader := bufio.NewReader(conn)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				line, err := reader.ReadBytes('\n')
				if err != nil {
					return
				}
				update, err := e.parseUpdate(string(line))
				if err != nil {
					continue
				}

				out <- update
			}
		}
	}()

	return out, nil
}

// startReading starts reading data from the connection
func (e *ExchangeSource) startReading(ctx context.Context) {
	scanner := bufio.NewScanner(e.conn)
	for scanner.Scan() {
		line := scanner.Text()
		update, err := e.parseUpdate(line)
		if err != nil {
			continue
		}
		select {
		case e.outChan <- update:
		case <-ctx.Done():
			return
		}
	}
}

// parseUpdate parses a price update from the raw data
func (e *ExchangeSource) parseUpdate(data string) (*model.PriceUpdate, error) {
	var raw struct {
		Symbol    string  `json:"symbol"`
		Price     float64 `json:"price"`
		Timestamp int64   `json:"timestamp"`
	}
	if err := json.Unmarshal([]byte(data), &raw); err != nil {
		return nil, err
	}
	if raw.Symbol == "" || raw.Price <= 0 || raw.Timestamp <= 0 {
		return nil, errors.New("invalid data")
	}
	tm := time.UnixMilli(raw.Timestamp)
	update := &model.PriceUpdate{
		Symbol:    raw.Symbol,
		Exchange:  e.Name,
		Price:     raw.Price,
		Timestamp: tm,
	}
	return update, nil
}

// reconnectWithBackoff attempts to reconnect with exponential backoff
func (e *ExchangeSource) reconnectWithBackoff(ctx context.Context) error {
	// Implementation omitted per request
	return nil
}
