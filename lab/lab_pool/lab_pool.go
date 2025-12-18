package main

import (
	"fmt"
	"sync"
)

type Job struct {
	ID     int
	Number int
}

type Result struct {
	JobID    int
	Value    int
	WorkerID int
}

func factorial(n int) int {
	result := 1
	for i := 1; i <= n; i++ {
		result *= i
	}
	return result
}

func worker(id int, wg *sync.WaitGroup, jobs <-chan Job, results chan<- Result) {
	defer wg.Done()

	for job := range jobs {

		res := factorial(job.Number)
		results <- Result{
			JobID:    job.ID,
			Value:    res,
			WorkerID: id,
		}
	}
}

func main() {

	numWorkers := 3
	numJobs := 10

	jobs := make(chan Job, numJobs)
	results := make(chan Result, numJobs)

	var wg sync.WaitGroup

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, &wg, jobs, results)
	}

	for j := 1; j <= numJobs; j++ {

		jobs <- Job{ID: j, Number: j + 4}
	}
	close(jobs)

	for a := 1; a <= numJobs; a++ {
		res := <-results
		fmt.Printf("Задача %d: Факториал %d = %d (считал Воркер %d)\n",
			res.JobID, res.JobID+4, res.Value, res.WorkerID)
	}

	wg.Wait()
	close(results)

	fmt.Println("\nВсе задачи завершены!")
}
