// L1.21 — Паттерн «Адаптер».
package main

import (
	"fmt"
	"time"
)

// Клиент ожидает этот интерфейс.
type Logger interface {
	Info(msg string)
	Error(msg string)
}

// У нас есть существующий несовместимый тип.
type LegacyPrinter struct{}

func (p *LegacyPrinter) Print(text string) {
	fmt.Println(text)
}

// Adapter делает LegacyPrinter совместимым с Logger.
type LegacyPrinterAdapter struct {
	prefix string
	legacy *LegacyPrinter
}

func NewLegacyPrinterAdapter(legacy *LegacyPrinter, prefix string) *LegacyPrinterAdapter {
	return &LegacyPrinterAdapter{legacy: legacy, prefix: prefix}
}

func (a *LegacyPrinterAdapter) Info(msg string) {
	a.legacy.Print(a.format("INFO", msg))
}

func (a *LegacyPrinterAdapter) Error(msg string) {
	a.legacy.Print(a.format("ERROR", msg))
}

func (a *LegacyPrinterAdapter) format(level, msg string) string {
	return fmt.Sprintf("%s [%s] %s: %s", time.Now().Format(time.RFC3339), a.prefix, level, msg)
}

// Клиентский код работает только с интерфейсом Logger.
func doWork(log Logger) {
	log.Info("start")
	log.Error("something went wrong")
	log.Info("finish")
}

func main() {
	legacy := &LegacyPrinter{}
	logger := NewLegacyPrinterAdapter(legacy, "L1.21")
	doWork(logger)
}
