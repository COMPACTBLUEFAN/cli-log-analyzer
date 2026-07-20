package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/COMPACTBLUEFAN/cli-log-analyzer/internal/parser"
)

func main() {

	filePath := flag.String("file", "", "путь к лог-файлу")
	levelFilter := flag.String("level", "", "уровень логов для фильтрации (INFO, WARN, ERROR)")

	showStats := flag.Bool("stats", false, "показывать статистику")

	flag.Parse()

	if *filePath == "" {
		fmt.Println("Ошибка: необходимо указать путь к файлу через флаг -file")
		flag.Usage()
		os.Exit(1)
	}

	entries, err := parser.ParseFile(*filePath)
	if err != nil {
		fmt.Printf("Ошибка при парсинге файла: %v\n", err)
		os.Exit(1)
	}
	if *showStats {
		stats := parser.Stats(entries)
		fmt.Printf("\nКоличество записей по уровням:\nINFO: %d\nWARN: %d\nERROR: %d\n", stats["INFO"], stats["WARN"], stats["ERROR"])
		fmt.Printf("Всего записей: %d\n", stats["TOTAL"])
		os.Exit(0)
	}

	if *levelFilter != "" {
		entries = parser.FilterByLevel(entries, *levelFilter)
	}

	for _, entry := range entries {
		fmt.Printf("%s %s %s\n", entry.Timestamp.Format("2006-01-02 15:04:05"), entry.Level, entry.Message)
	}
}
