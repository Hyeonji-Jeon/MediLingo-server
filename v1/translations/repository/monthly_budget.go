package repository

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

var ErrMonthlyLimit = errors.New("monthly translation character limit reached")
var ErrUsageUnavailable = errors.New("translation usage cannot be safely recorded")

var usageMutex sync.Mutex
var pacificTime, pacificTimeError = time.LoadLocation("America/Los_Angeles")

type monthlyBudget struct {
	directory string
	limit     int
}

func (b monthlyBudget) reserve(now time.Time, characters int) error {
	if characters > b.limit {
		return ErrMonthlyLimit
	}
	if characters < 1 || pacificTimeError != nil {
		return ErrUsageUnavailable
	}
	usageMutex.Lock()
	defer usageMutex.Unlock()

	local := now.In(pacificTime)
	if local.Add(googleTimeout).Month() != local.Month() {
		return ErrUsageUnavailable
	}
	if err := os.MkdirAll(b.directory, 0700); err != nil {
		return ErrUsageUnavailable
	}
	lock := filepath.Join(b.directory, ".lock")
	// Exclusive creation prevents separate server processes on the same disk
	// from admitting requests based on the same remaining allowance.
	if err := os.Mkdir(lock, 0700); err != nil {
		return ErrUsageUnavailable
	}
	defer os.Remove(lock)

	path := filepath.Join(b.directory, local.Format("2006-01")+".usage")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)
	if err != nil {
		return ErrUsageUnavailable
	}
	defer file.Close()

	used, err := readUsage(file)
	if err != nil {
		return ErrUsageUnavailable
	}
	if used > b.limit-characters {
		return ErrMonthlyLimit
	}
	if _, err := fmt.Fprintln(file, characters); err != nil {
		return ErrUsageUnavailable
	}
	if err := file.Sync(); err != nil {
		return ErrUsageUnavailable
	}
	return nil
}

func readUsage(file io.Reader) (int, error) {
	reader := bufio.NewReader(file)
	used := 0
	for {
		line, err := reader.ReadString('\n')
		if err == io.EOF && line == "" {
			return used, nil
		}
		if err != nil {
			return 0, ErrUsageUnavailable
		}
		count, err := strconv.Atoi(strings.TrimSuffix(line, "\n"))
		if err != nil || count <= 0 || count > freeMonthlyCharacters-used {
			return 0, ErrUsageUnavailable
		}
		used += count
	}
}
