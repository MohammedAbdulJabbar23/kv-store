package wal

import (
	"bufio"
	"os"
	"sync"
)

type WalLog struct {
	file *os.File
	mu sync.Mutex
}

func NewWal(path string) (*WalLog, error) {
    // Always open with write + create + append + sync
    f, err := os.OpenFile(path,
        os.O_CREATE|os.O_RDWR|os.O_APPEND|os.O_SYNC,
        0644)
    if err != nil {
        return nil, err
    }
    return &WalLog{file: f}, nil
}

func (w *WalLog) Append(entry string) error {
    w.mu.Lock()
    defer w.mu.Unlock()

    // Add newline so entries are readable
    _, err := w.file.WriteString(entry + "\n")
    return err
}

func (w *WalLog) Close() error {
    return w.file.Close()
}

func (w *WalLog) Replay(apply func(line string)) error {
    if _, err := w.file.Seek(0, 0); err != nil {
        return err
    }

    scanner := bufio.NewScanner(w.file)
    for scanner.Scan() {
        apply(scanner.Text())
    }
    return scanner.Err()
}
