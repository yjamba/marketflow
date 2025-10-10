package exchange

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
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
	cancel    context.CancelFunc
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
	ctx, cancel := context.WithCancel(ctx)
	e.cancel = cancel
	go e.startReading(ctx)
	return nil
}

// Disconnect closes the connection to the market data source
func (e *ExchangeSource) Disconnect(ctx context.Context) error {
	if e.conn != nil {
		if err := e.conn.Close(); err != nil {
			return err
		}
	}
	if e.cancel != nil {
		e.cancel()
	}
	e.connected = false
	if e.conn != nil {
		return e.conn.Close()
	}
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
	return &model.ExchangeStatus{
		Name:      e.Name,
		Connected: e.connected,
		Port:      e.port,
	}, nil
}

// Subscribe sets up a channel to receive price updates
func (e *ExchangeSource) Subscribe(ctx context.Context) (<-chan *model.PriceUpdate, error) {
	if !e.connected {
		return nil, errors.New("not connected to exchange")
	}
	return e.outChan, nil
	if !e.connected {
		return nil, errors.New("not connected to exchange")
	}
	return e.outChan, nil
}

// startReading starts reading data from the connection
func (e *ExchangeSource) startReading(ctx context.Context) {
	defer func() {
		e.connected = false
		if e.conn != nil {
			e.conn.Close()
		}
	}()

	scanner := bufio.NewScanner(e.conn)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			slog.Info("Stopping reading from exchange", "exchange", e.Name)
			return
		default:
		}

		line := scanner.Text()
		update, err := e.parseUpdate(line)
		if err != nil {
			slog.Debug("Failed to parse update", "exchange", e.Name, "error", err)
			continue
		}

		select {
		case e.outChan <- update:
		case <-ctx.Done():
			return
		}
	}

	if err := scanner.Err(); err != nil {
		slog.Warn("Scanner error, attempting reconnect", "exchange", e.Name, "error", err)
		e.reconnectWithBackoff(ctx)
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
	backoff := time.Second
	maxBackoff := 60 * time.Second
	attempts := 0

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		attempts++
		slog.Info("Attempting to reconnect",
			"exchange", e.Name,
			"attempt", attempts,
			"backoff", backoff)

		if err := e.Connect(ctx); err != nil {
			slog.Warn("Reconnection failed",
				"exchange", e.Name,
				"attempt", attempts,
				"error", err)

			// Exponential backoff with max limit
			time.Sleep(backoff)
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			continue
		}

		slog.Info("Reconnected successfully",
			"exchange", e.Name,
			"attempts", attempts)
		return nil
	}
}

        // ждём backoff
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-time.After(backoff):
        }

        // увеличиваем задержку до какого-то предела (например, 1 минута)
        if backoff < time.Minute {
            backoff *= 2
        }
    }
}