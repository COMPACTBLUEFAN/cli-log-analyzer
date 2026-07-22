package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/COMPACTBLUEFAN/cli-log-analyzer/internal/parser"
)

type Config struct {
	File  string
	Level string
	Stats bool
	JSON  bool
}

func main() {
	var cfg Config

	flag.StringVar(&cfg.File, "file", "", "путь к лог-файлу")
	flag.StringVar(&cfg.Level, "level", "", "уровень логов для фильтрации (INFO, WARN, ERROR)")
	flag.BoolVar(&cfg.Stats, "stats", false, "показывать статистику")
	flag.BoolVar(&cfg.JSON, "json", false, "вывод в формате JSON")

	flag.Parse()

	if cfg.File == "" {
		fmt.Println("Ошибка: необходимо указать путь к файлу через флаг -file")
		flag.Usage()
		os.Exit(1)
	}

	entries, err := parser.ParseFile(cfg.File)
	if err != nil {
		fmt.Printf("Ошибка при парсинге файла: %v\n", err)
		os.Exit(1)
	}

	if cfg.Stats {
		stats := parser.Stats(entries)
		fmt.Printf("\nКоличество записей по уровням:\nINFO: %d\nWARN: %d\nERROR: %d\n", stats["INFO"], stats["WARN"], stats["ERROR"])
		fmt.Printf("Всего записей: %d\n", stats["TOTAL"])
		os.Exit(0)
	}

	if cfg.Level != "" {
		entries = parser.FilterByLevel(entries, cfg.Level)
	}

	if cfg.JSON {
		// Создаем временный срез структур, чтобы ключи были с маленькой буквы, 
		// шли в нужном порядке и дата была отформатирована как на скриншоте (без T и Z)
		var formattedEntries []struct {
			Timestamp string `json:"timestamp"`
			Level     string `json:"level"`
			Message   string `json:"message"`
		}
		for _, entry := range entries {
			formattedEntries = append(formattedEntries, struct {
				Timestamp string `json:"timestamp"`
				Level     string `json:"level"`
				Message   string `json:"message"`
			}{
				Timestamp: entry.Timestamp.Format("2006-01-02 15:04:05"),
				Level:     entry.Level,
				Message:   entry.Message,
			})
		}

		jsonData, err := json.MarshalIndent(formattedEntries, "", "  ")
		if err != nil {
			fmt.Printf("Ошибка при генерации JSON: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(jsonData))
	} else {
		for _, entry := range entries {
			fmt.Printf("%s %s %s\n", entry.Timestamp.Format("2006-01-02 15:04:05"), entry.Level, entry.Message)
		}
	}
}
