package exchange

import (
	"bufio"
	"encoding/json"
	"fmt"
	"marketflow/internal/domain"
	"net"
	"time"
)

type Adapter struct {
	Addr   string
	Name   string
	Output chan<- domain.PriceUpdate
}

func (a *Adapter) Start() error {
	conn, err := net.Dial("tcp", a.Addr)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", a.Addr, err)
	}

	go func() {
		defer conn.Close()
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			line := scanner.Bytes()
			var update domain.PriceUpdate
			if err := json.Unmarshal(line, &update); err != nil {
				fmt.Println("parse error:", err)
				continue
			}
			update.Exchange = a.Name
			update.Timestamp = time.Now().UnixMilli()
			a.Output <- update
		}
	}()

	return nil
}
