package scheduler

import (
	"errors"
	"image"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Dasongzi1366/AutoGo/storages"
	"sunch/superbin-cookie-autogo/internal/config"
	"sunch/superbin-cookie-autogo/internal/core"
)

const storageTable = "cookie_scheduler"

var errInvalidTime = errors.New("invalid time format")

// Task 代表一个可调度的任务
type Task struct {
	ID            string
	Name          string
	Priority      int
	Interval      time.Duration
	WindowStart   string
	WindowEnd     string
	MaxRunsPerDay int
	Precondition  func(ctx *core.Context, img *image.NRGBA) bool
	Run           func(ctx *core.Context, img *image.NRGBA) error
}

// Scheduler 任务调度器
type Scheduler struct {
	Cfg   *config.Config
	Tasks []*Task
}

func NewScheduler(cfg *config.Config) *Scheduler {
	s := &Scheduler{Cfg: cfg}
	return s
}

// Register 注册任务
func (s *Scheduler) Register(t *Task) {
	s.Tasks = append(s.Tasks, t)
}

// Next 返回当前最高优先级的就绪任务，没有则返回 nil
func (s *Scheduler) Next(ctx *core.Context, img *image.NRGBA) *Task {
	now := time.Now()
	var ready []*Task
	for _, t := range s.Tasks {
		if !s.isReady(t, now, ctx, img) {
			continue
		}
		ready = append(ready, t)
	}
	if len(ready) == 0 {
		return nil
	}
	sort.Slice(ready, func(i, j int) bool {
		return ready[i].Priority < ready[j].Priority
	})
	return ready[0]
}

// MarkRun 标记任务已运行
func (s *Scheduler) MarkRun(t *Task) {
	now := time.Now()
	storages.Put(storageTable, t.ID+"_last", now.Format(time.RFC3339))
	count := s.RunCountToday(t)
	storages.Put(storageTable, t.ID+"_count", strconv.Itoa(count+1))
}

// LastRun 获取任务上次运行时间
func (s *Scheduler) LastRun(t *Task) time.Time {
	v := storages.Get(storageTable, t.ID+"_last")
	if v == "" {
		return time.Time{}
	}
	tm, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}
	}
	return tm
}

// RunCountToday 获取任务今日运行次数
func (s *Scheduler) RunCountToday(t *Task) int {
	v := storages.Get(storageTable, t.ID+"_count")
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return n
}

// ResetDailyCounts 重置每日计数
func (s *Scheduler) ResetDailyCounts() {
	for _, t := range s.Tasks {
		storages.Put(storageTable, t.ID+"_count", "0")
	}
}

// isReady 判断单个任务是否就绪
func (s *Scheduler) isReady(t *Task, now time.Time, ctx *core.Context, img *image.NRGBA) bool {
	if t.MaxRunsPerDay > 0 && s.RunCountToday(t) >= t.MaxRunsPerDay {
		return false
	}
	if !s.inWindow(t, now) {
		return false
	}
	last := s.LastRun(t)
	if !last.IsZero() && now.Sub(last) < t.Interval {
		return false
	}
	if t.Precondition != nil && !t.Precondition(ctx, img) {
		return false
	}
	return true
}

// inWindow 检查当前时间是否在任务时间窗内
func (s *Scheduler) inWindow(t *Task, now time.Time) bool {
	if t.WindowStart == "" || t.WindowEnd == "" {
		return true
	}
	start, err1 := parseHM(t.WindowStart)
	end, err2 := parseHM(t.WindowEnd)
	if err1 != nil || err2 != nil {
		return true
	}
	cur := now.Hour()*60 + now.Minute()
	return cur >= start && cur <= end
}

func parseHM(s string) (int, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, errInvalidTime
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, errInvalidTime
	}
	return h*60 + m, nil
}
