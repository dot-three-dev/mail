package worker

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type Job struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	Payload     string     `json:"payload"`
	Status      string     `json:"status"`
	Attempts    int        `json:"attempts"`
	MaxAttempts int        `json:"max_attempts"`
	ErrorMsg    string     `json:"error_msg,omitempty"`
	ScheduledAt time.Time  `json:"scheduled_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Queue struct {
	mu         sync.RWMutex
	jobs       map[string]*Job
	pending    []*Job
	processing map[string]*Job
	workers    int
	handlers   map[string]JobHandler
}

type JobHandler func(ctx context.Context, payload string) error

func NewQueue(workers int) *Queue {
	return &Queue{
		jobs:       make(map[string]*Job),
		pending:    make([]*Job, 0),
		processing: make(map[string]*Job),
		workers:    workers,
		handlers:   make(map[string]JobHandler),
	}
}

func (q *Queue) RegisterHandler(jobType string, handler JobHandler) {
	q.handlers[jobType] = handler
}

func (q *Queue) Enqueue(ctx context.Context, jobType, payload string) (*Job, error) {
	job := &Job{
		ID:          generateID(),
		Type:        jobType,
		Payload:     payload,
		Status:      "pending",
		Attempts:    0,
		MaxAttempts: 5,
		ScheduledAt: time.Now().UTC(),
		CreatedAt:   time.Now().UTC(),
	}

	q.mu.Lock()
	q.jobs[job.ID] = job
	q.pending = append(q.pending, job)
	q.mu.Unlock()

	return job, nil
}

func (q *Queue) Get(id string) *Job {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.jobs[id]
}

func (q *Queue) List() []*Job {
	q.mu.RLock()
	defer q.mu.RUnlock()

	jobs := make([]*Job, 0, len(q.jobs))
	for _, job := range q.jobs {
		jobs = append(jobs, job)
	}
	return jobs
}

func (q *Queue) Start(ctx context.Context, workerCount int) {
	for i := 0; i < workerCount; i++ {
		go q.worker(ctx, i)
	}
}

func (q *Queue) worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			job := q.dequeue()
			if job == nil {
				time.Sleep(100 * time.Millisecond)
				continue
			}

			q.process(ctx, job)
		}
	}
}

func (q *Queue) dequeue() *Job {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.pending) == 0 {
		return nil
	}

	job := q.pending[0]
	q.pending = q.pending[1:]
	job.Status = "running"
	job.StartedAt = func() *time.Time { t := time.Now().UTC(); return &t }()
	q.processing[job.ID] = job

	return job
}

func (q *Queue) process(ctx context.Context, job *Job) {
	handler, exists := q.handlers[job.Type]
	if !exists {
		job.Status = "failed"
		job.ErrorMsg = "no handler registered for job type"
		job.CompletedAt = func() *time.Time { t := time.Now().UTC(); return &t }()
		q.mu.Lock()
		delete(q.processing, job.ID)
		q.mu.Unlock()
		return
	}

	err := handler(ctx, job.Payload)
	q.mu.Lock()
	defer q.mu.Unlock()

	job.Attempts++

	if err != nil {
		job.ErrorMsg = err.Error()
		if job.Attempts >= job.MaxAttempts {
			job.Status = "failed"
		} else {
			job.Status = "pending"
			retryDelay := time.Duration(1<<uint(job.Attempts)) * time.Second
			if retryDelay > 5*time.Minute {
				retryDelay = 5 * time.Minute
			}
			job.ScheduledAt = time.Now().UTC().Add(retryDelay)
			q.pending = append(q.pending, job)
		}
	} else {
		job.Status = "completed"
		job.CompletedAt = func() *time.Time { t := time.Now().UTC(); return &t }()
	}

	delete(q.processing, job.ID)
}

func (q *Queue) Retry(ctx context.Context, jobID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	job, exists := q.jobs[jobID]
	if !exists {
		return nil
	}

	if job.Status != "failed" {
		return nil
	}

	job.Status = "pending"
	job.Attempts = 0
	job.ErrorMsg = ""
	job.ScheduledAt = time.Now().UTC()
	q.pending = append(q.pending, job)

	return nil
}

func (q *Queue) Delete(jobID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	job, exists := q.jobs[jobID]
	if !exists {
		return nil
	}

	if job.Status == "running" {
		return nil
	}

	delete(q.jobs, jobID)
	return nil
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
