package main

import (
	"fmt"
	"sync"
	"time"
)

type DownloadJob struct {
	ID  int
	URL string
}

type DownloadResult struct {
	JobID    int
	URL      string
	Status   string
	WorkerID int
}

func downloadWorker(id int, wg *sync.WaitGroup, jobs <-chan DownloadJob, results chan<- DownloadResult) {
	defer wg.Done()

	for job := range jobs {

		time.Sleep(time.Duration(100*(id+job.ID%3)) * time.Millisecond)

		results <- DownloadResult{
			JobID:    job.ID,
			URL:      job.URL,
			Status:   "Скачано",
			WorkerID: id,
		}
	}
}

func main() {

	numWorkers := 3
	urls := []string{
		"https://site1.com",
		"https://site2.com",
		"https://site3.com",
		"https://site4.com",
		"https://site5.com",
	}
	numJobs := len(urls)

	jobs := make(chan DownloadJob, numJobs)
	results := make(chan DownloadResult, numJobs)

	var wg sync.WaitGroup

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go downloadWorker(w, &wg, jobs, results)
	}

	for j := 0; j < numJobs; j++ {
		jobs <- DownloadJob{
			ID:  j + 1,
			URL: urls[j],
		}
	}
	close(jobs)

	for a := 0; a < numJobs; a++ {
		res := <-results
		fmt.Printf("Задача %d: %s - %s (Воркер %d)\n",
			res.JobID, res.URL, res.Status, res.WorkerID)
	}

	wg.Wait()
	close(results)

	fmt.Println("\nВсе скачивания завершены!")
}
