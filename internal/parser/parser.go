package parser

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type LogEntry struct {
	Timestamp time.Time
	Level     string // "INFO", "WARN", "ERROR"
	Message   string
}

func ParseLine(line string) (LogEntry, error) {

	parts := strings.Fields(line)
	if len(parts) < 4 {
		return LogEntry{}, fmt.Errorf("invalid log format")
	}
	result := LogEntry{}
	timestampStr := fmt.Sprintf("%s %s", parts[0], parts[1])
	timeTemplate := "2006-01-02 15:04:05"
	t, err := time.Parse(timeTemplate, timestampStr)
	if err != nil {
		return LogEntry{}, fmt.Errorf("failed to parse timestamp: %v", err)
	}
	result.Timestamp = t
	result.Level = strings.ToUpper(parts[2])
	result.Message = strings.Join(parts[3:], " ")
	return result, nil
}

func FilterByLevel(entries []LogEntry, level string) []LogEntry {
	filteredLogs := []LogEntry{}
	for _, entry := range entries {
		if entry.Level == level {
			filteredLogs = append(filteredLogs, entry)
		}
	}
	return filteredLogs
}

func ParseFile(filename string) ([]LogEntry, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	entries := []LogEntry{}

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		entry, err := ParseLine(line)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}

func Stats(entries []LogEntry) map[string]int {

	stats := make(map[string]int)

	for _, entry := range entries {
		stats[entry.Level]++

		stats["TOTAL"]++
	}
	return stats
}
