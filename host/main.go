package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

type PingResult struct {
	Host    string
	Alive   bool
	Latency time.Duration
	Err     error
}

func main() {
	var filePath string
	var monitorMode bool
	var timeoutVal time.Duration
	
	flag.StringVar(&filePath, "file", "hosts.txt", "файл со списком хостов")
	flag.BoolVar(&monitorMode, "monitor", false, "включить режим мониторинга")
	flag.DurationVar(&timeoutVal, "timeout", 2*time.Second, "таймаут подключения")
	flag.Parse()

	fmt.Println("Пинговалка")
	fmt.Printf("Режим мониторинга: %v\n", monitorMode)
	fmt.Printf("Файл с хостами: %s\n", filePath)
	fmt.Printf("Таймаут: %v\n", timeoutVal)
	fmt.Println()

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Ошибка при открытии файла: %v\n", err)
		return
	}
	defer file.Close()

	var hosts []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" && line[0] != '#' {
			hosts = append(hosts, line)
		}
	}

	if len(hosts) == 0 {
		fmt.Println("В файле нет хостов для проверки")
		return
	}

	fmt.Println("Загруженные хосты:")
	for i, h := range hosts {
		fmt.Printf("  %d. %s\n", i+1, h)
	}
	fmt.Println()

	fmt.Println("Начинаю проверку...")
	fmt.Println()

	for i, host := range hosts {
		fmt.Printf("[%d/%d] Проверка %s: ", i+1, len(hosts), host)
		
		start := time.Now()
		conn, err := net.DialTimeout("tcp", host+":80", timeoutVal)
		
		if err != nil {
			fmt.Printf("не отвечает (%v)\n", err)
		} else {
			conn.Close()
			fmt.Printf("доступен (время отклика %v)\n", time.Since(start))
		}
	}

	fmt.Println()
	fmt.Println("Проверка завершена")
}

func readHosts(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var result []string
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		if line != "" && line[0] != '#' {
			result = append(result, line)
		}
	}
	
	if s.Err() != nil {
		return nil, s.Err()
	}
	
	return result, nil
}