package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Report armazena as métricas do teste de carga
type Report struct {
	TotalTime       time.Duration
	TotalRequests   int
	StatusCodes     map[int]int
	SuccessRequests int
	mu              sync.Mutex
}

// AddResult adiciona o resultado de uma requisição ao relatório
func (r *Report) AddResult(statusCode int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.TotalRequests++
	r.StatusCodes[statusCode]++

	if statusCode == http.StatusOK {
		r.SuccessRequests++
	}
}

// PrintReport imprime o relatório final
func (r *Report) PrintReport() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("RELATÓRIO DE TESTE DE CARGA")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Tempo total gasto: %v\n", r.TotalTime)
	fmt.Printf("Quantidade total de requests: %d\n", r.TotalRequests)
	fmt.Printf("Requests com status 200 (Sucesso): %d\n", r.SuccessRequests)
	fmt.Println("\nDistribuição de códigos de status HTTP:")
	fmt.Println(strings.Repeat("-", 60))

	for code, count := range r.StatusCodes {
		percentage := float64(count) / float64(r.TotalRequests) * 100
		fmt.Printf("  Status %d: %d requisições (%.2f%%)\n", code, count, percentage)
	}

	fmt.Println(strings.Repeat("=", 60))
}

// makeRequest realiza uma requisição HTTP e retorna o status code
func makeRequest(url string, client *http.Client) int {
	resp, err := client.Get(url)
	if err != nil {
		// Em caso de erro de rede, retorna status 0
		return 0
	}
	defer resp.Body.Close()

	return resp.StatusCode
}

// worker processa requisições do canal de trabalho
func worker(id int, url string, jobs <-chan int, results chan<- int, client *http.Client, wg *sync.WaitGroup) {
	defer wg.Done()

	for range jobs {
		statusCode := makeRequest(url, client)
		results <- statusCode
	}
}

func main() {
	// Definição dos parâmetros CLI
	url := flag.String("url", "", "URL do serviço a ser testado")
	requests := flag.Int("requests", 0, "Número total de requests")
	concurrency := flag.Int("concurrency", 1, "Número de chamadas simultâneas")

	flag.Parse()

	// Validação dos parâmetros
	if *url == "" {
		fmt.Println("Erro: O parâmetro --url é obrigatório")
		flag.Usage()
		os.Exit(1)
	}

	if *requests <= 0 {
		fmt.Println("Erro: O parâmetro --requests deve ser maior que 0")
		flag.Usage()
		os.Exit(1)
	}

	if *concurrency <= 0 {
		fmt.Println("Erro: O parâmetro --concurrency deve ser maior que 0")
		flag.Usage()
		os.Exit(1)
	}

	// Exibir configurações do teste
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("INICIANDO TESTE DE CARGA")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("URL: %s\n", *url)
	fmt.Printf("Total de Requests: %d\n", *requests)
	fmt.Printf("Concorrência: %d\n", *concurrency)
	fmt.Println(strings.Repeat("=", 60) + "\n")

	// Inicializar relatório
	report := &Report{
		StatusCodes: make(map[int]int),
	}

	// Criar cliente HTTP com timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Canais para distribuição de trabalho
	jobs := make(chan int, *requests)
	results := make(chan int, *requests)

	// Iniciar cronômetro
	startTime := time.Now()

	// Criar workers
	var wg sync.WaitGroup
	numWorkers := *concurrency

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(i, *url, jobs, results, client, &wg)
	}

	// Enviar trabalhos para os workers
	go func() {
		for i := 0; i < *requests; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	// Aguardar todos os workers terminarem
	go func() {
		wg.Wait()
		close(results)
	}()

	// Coletar resultados
	processedCount := 0
	lastPrint := time.Now()

	for statusCode := range results {
		report.AddResult(statusCode)
		processedCount++

		// Exibir progresso a cada segundo
		if time.Since(lastPrint) >= 1*time.Second {
			fmt.Printf("Progresso: %d/%d requisições completadas (%.2f%%)\n",
				processedCount, *requests, float64(processedCount)/float64(*requests)*100)
			lastPrint = time.Now()
		}
	}

	// Finalizar cronômetro
	report.TotalTime = time.Since(startTime)

	// Exibir progresso final
	fmt.Printf("Progresso: %d/%d requisições completadas (100.00%%)\n", processedCount, *requests)

	// Imprimir relatório
	report.PrintReport()
}
