package app

import (
	"sync"
	"time"
)

type Scheduler struct {
	mu    sync.Mutex
	queue []Reminder
}

// Adds a reminder to the reminder queue.
func (s *Scheduler) Enqueue(reminder Reminder) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queue = append(s.queue, reminder)
}

func (s *Scheduler) List() []Reminder {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queue
}

func (s *Scheduler) peek() *Reminder {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queue) == 0 {
		return nil
	}
	return &s.queue[0]
}

// Get the front reminder from the queue.
func (s *Scheduler) next() *Reminder {
	if r := s.peek(); r == nil {
		return nil
	} else {
		s.queue = s.queue[1:]
		return r
	}
}

func (s *Scheduler) schedule(reminder *Reminder) func() {
	return func() {
		time.Sleep(time.Second * time.Duration(reminder.DelaySeconds))
		SendReminder(reminder)
	}
}

// Schedules notifications to be sent for reminders after their
// specified delay period is over.
func (s *Scheduler) Process() {
	for {
		r := s.next()
		if r == nil {
			time.Sleep(50 * time.Millisecond)
			continue
		}
		go s.schedule(r)()
	}
}
