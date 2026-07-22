package parser

import (
	"reflect"
	"testing"
	"time"
)

// Функция, которую мы будем тестировать (в TDD тесты пишутся ДО самой функции).
// Она должна принимать строку лога и возвращать структуру LogEntry и ошибку.
func TestParseLine(t *testing.T) {
	// 1. Создаем структуру (шаблон) для одного тестового случая
	type testCase struct {
		name          string // Название теста (для удобства)
		inputLine     string // Входная строка, которую будем парсить
		wantErr       bool   // Ожидаем ли мы ошибку? (true/false)
		expectedLevel string // Какой уровень лога ожидаем
		expectedMsg   string // Какое сообщение ожидаем
	}

	// 2. Создаем "таблицу" (слайс) с нашими тестовыми сценариями
	tests := []testCase{
		{
			name:          "Valid INFO line",
			inputLine:     "2026-06-01 10:00:01 INFO  Server started on port 8080",
			wantErr:       false,
			expectedLevel: "INFO",
			expectedMsg:   "Server started on port 8080",
		},
		{
			name:          "Invalid format",
			inputLine:     "INFO  Server started on port 8080",
			wantErr:       true,
			expectedLevel: "",
			expectedMsg:   "",
		},
	}

	// 3. Запускаем цикл по всем тестам
	for _, tc := range tests {
		// t.Run запускает подтест с красивым именем
		t.Run(tc.name, func(t *testing.T) {

			// Вызываем функцию, КОТОРОЙ ЕЩЕ НЕТ (это нормально для TDD)
			entry, err := ParseLine(tc.inputLine)

			// Проверяем ошибку: совпадает ли наличие ошибки с нашими ожиданиями
			hasError := (err != nil)
			if hasError != tc.wantErr {
				t.Fatalf("ParseLine() вернула ошибку: %v, а ожидалось wantErr: %v", err, tc.wantErr)
			}

			// Если ошибки не ждали, проверяем поля структуры
			if !tc.wantErr {
				if entry.Level != tc.expectedLevel {
					t.Errorf("Уровень не совпал. Получили: %s, ожидаем: %s", entry.Level, tc.expectedLevel)
				}
				if entry.Message != tc.expectedMsg {
					t.Errorf("Сообщение не совпало. Получили: %s, ожидаем: %s", entry.Message, tc.expectedMsg)
				}
			}
		})
	}
}

func TestFilterByLevel(t *testing.T) {
	type testCase struct {
		name         string
		inputLogs    []LogEntry
		level        string
		expectedLogs []LogEntry
	}

	tests := []testCase{
		{
			name: "Filter by ERROR",
			inputLogs: []LogEntry{
				{Level: "INFO", Message: "Log 1"},
				{Level: "ERROR", Message: "Log 2"},
				{Level: "INFO", Message: "Log 3"},
			},
			level: "ERROR",
			expectedLogs: []LogEntry{
				{Level: "ERROR", Message: "Log 2"},
			},
		},
		{
			name:         "Filter empty logs",
			inputLogs:    []LogEntry{},
			level:        "INFO",
			expectedLogs: []LogEntry{},
		},
		{
			name: "No match",
			inputLogs: []LogEntry{
				{Level: "INFO", Message: "Log 1"},
				{Level: "WARN", Message: "Log 2"},
			},
			level:        "ERROR",
			expectedLogs: []LogEntry{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logs := FilterByLevel(tc.inputLogs, tc.level)

			// В Go пустой слайс []T{} и nil-слайс — это разные вещи для reflect.DeepEqual.
			// Поэтому для пустых ожиданий надежнее просто проверять длину.
			if len(tc.expectedLogs) == 0 {
				if len(logs) != 0 {
					t.Errorf("FilterByLevel() вернул %d элементов, а ожидалось 0", len(logs))
				}
			} else if !reflect.DeepEqual(logs, tc.expectedLogs) {
				t.Errorf("FilterByLevel() = %v, want %v", logs, tc.expectedLogs)
			}
		})
	}
}

// Вспомогательная функция для тестов, чтобы не писать обработку ошибок каждый раз
func mustParseTime(value string) time.Time {
	// В Go магическая дата для шаблона времени (Layout): 2006-01-02 15:04:05
	parsedTime, _ := time.Parse("2006-01-02 15:04:05", value)
	return parsedTime
}

func TestParseFile(t *testing.T) {
	type testCase struct {
		name         string
		inputContent string
		expectedLogs []LogEntry
		wantErr      bool
	}
	tests := []testCase{
		{
			name:         "Parse valid file",
			inputContent: "../../testdata/sample.log",
			expectedLogs: []LogEntry{
				{Timestamp: mustParseTime("2026-06-01 10:00:01"), Level: "INFO", Message: "Server started on port 8080"},
				{Timestamp: mustParseTime("2026-06-01 10:00:15"), Level: "WARN", Message: "High memory usage: 85%"},
				{Timestamp: mustParseTime("2026-06-01 10:01:02"), Level: "ERROR", Message: "Database connection failed: timeout"},
				{Timestamp: mustParseTime("2026-06-01 10:01:05"), Level: "INFO", Message: "Retrying connection..."},
				{Timestamp: mustParseTime("2026-06-01 10:01:10"), Level: "INFO", Message: "Connection restored"},
				{Timestamp: mustParseTime("2026-06-01 10:02:00"), Level: "ERROR", Message: "Disk space low: 5% remaining"},
				{Timestamp: mustParseTime("2026-06-01 10:03:00"), Level: "WARN", Message: "Slow query detected: 2500ms"},
				{Timestamp: mustParseTime("2026-06-01 10:04:00"), Level: "INFO", Message: "Backup completed successfully"},
				{Timestamp: mustParseTime("2026-06-01 10:05:00"), Level: "INFO", Message: "User 'admin' logged in"},
				{Timestamp: mustParseTime("2026-06-01 10:06:12"), Level: "WARN", Message: "API rate limit approached for IP 192.168.1.5"},
				{Timestamp: mustParseTime("2026-06-01 10:07:33"), Level: "INFO", Message: "Processing batch job #402"},
				{Timestamp: mustParseTime("2026-06-01 10:08:45"), Level: "ERROR", Message: "Failed to send email to 'user@example.com'"},
				{Timestamp: mustParseTime("2026-06-01 10:09:10"), Level: "INFO", Message: "Batch job #402 completed"},
				{Timestamp: mustParseTime("2026-06-01 10:10:00"), Level: "WARN", Message: "High CPU usage: 92%"},
				{Timestamp: mustParseTime("2026-06-01 10:11:05"), Level: "INFO", Message: "Scaling up worker nodes"},
				{Timestamp: mustParseTime("2026-06-01 10:12:30"), Level: "INFO", Message: "New worker node initialized"},
				{Timestamp: mustParseTime("2026-06-01 10:15:00"), Level: "ERROR", Message: "Cache server unreachable"},
				{Timestamp: mustParseTime("2026-06-01 10:15:05"), Level: "INFO", Message: "Attempting to reconnect to cache..."},
				{Timestamp: mustParseTime("2026-06-01 10:15:20"), Level: "INFO", Message: "Cache connection successful"},
				{Timestamp: mustParseTime("2026-06-01 10:16:00"), Level: "WARN", Message: "Response time degraded"},
			},
			wantErr: false,
		},
		{
			name:         "File not found",
			inputContent: "../../testdata/ghost.log",
			expectedLogs: []LogEntry{},
			wantErr:      true,
		},
		{
			name:         "Parse empty file",
			inputContent: "../../testdata/empty.log",
			expectedLogs: []LogEntry{},
			wantErr:      false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logs, err := ParseFile(tc.inputContent)
			hasError := (err != nil)
			if hasError != tc.wantErr {
				t.Fatalf("ParseFile() вернула ошибку: %v, ожидалось wantErr: %v", err, tc.wantErr)
			}

			if !tc.wantErr {
				if len(tc.expectedLogs) == 0 {
					if len(logs) != 0 {
						t.Errorf("ParseFile() вернул %d элементов, а ожидалось 0", len(logs))
					}
				} else if !reflect.DeepEqual(logs, tc.expectedLogs) {
					t.Errorf("ParseFile() вернула не те логи.\nПолучили: %v\nОжидали: %v", logs, tc.expectedLogs)
				}
			}
		})
	}
}

func TestStats(t *testing.T) {
	entries, err := ParseFile("../../testdata/sample.log")
	if err != nil {
		t.Fatalf("Ошибка парсинга файла: %v", err)
	}

	stats := Stats(entries)

	if stats["INFO"] != 11 {
		t.Errorf("Неверное количество INFO логов, ожидалось 11, получено %d", stats["INFO"])
	}

	if stats["WARN"] != 5 {
		t.Errorf("Неверное количество WARN логов, ожидалось 5, получено %d", stats["WARN"])
	}

	if stats["ERROR"] != 4 {
		t.Errorf("Неверное количество ERROR логов, ожидалось 4, получено %d", stats["ERROR"])
	}
}
