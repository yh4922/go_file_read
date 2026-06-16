# 长代码滚动测试

这份 Markdown 内嵌了一个较长的 Go 代码块，用于验证 Monaco 在 Markdown 预览里的边界滚动行为。

## 测试要点

- 在下面的代码框内向下滚到底部，继续滚 → 页面应该接着向下滚动到「测试结束」
- 在代码框内向上滚到顶部，继续滚 → 页面应该向上滚动
- 代码框内部滚动应该正常工作

## 示例代码

```go
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// WorkerPool 是一个固定大小的 worker 池。
type WorkerPool struct {
	size    int
	tasks   chan Task
	results chan Result
	wg      sync.WaitGroup
	stop    chan struct{}
}

// Task 是提交给池的任务。
type Task struct {
	ID    int
	Input any
}

// Result 是任务的执行结果。
type Result struct {
	TaskID int
	Output any
	Err    error
}

// NewWorkerPool 创建一个新的 worker 池。
func NewWorkerPool(size int, queueSize int) *WorkerPool {
	return &WorkerPool{
		size:    size,
		tasks:   make(chan Task, queueSize),
		results: make(chan Result, queueSize),
		stop:    make(chan struct{}),
	}
}

// Start 启动所有 worker。
func (p *WorkerPool) Start() {
	for i := 0; i < p.size; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

// worker 是单个工作协程的主循环。
func (p *WorkerPool) worker(id int) {
	defer p.wg.Done()
	for {
		select {
		case task, ok := <-p.tasks:
			if !ok {
				return
			}
			res := Result{TaskID: task.ID}
			res.Output, res.Err = p.process(task)
			p.results <- res
		case <-p.stop:
			return
		}
	}
}

// process 执行单个任务的实际逻辑。
func (p *WorkerPool) process(task Task) (any, error) {
	// 模拟耗时工作
	time.Sleep(10 * time.Millisecond)
	return fmt.Sprintf("worker processed task %d: %v", task.ID, task.Input), nil
}

// Submit 提交一个任务到池中（非阻塞，队列满时阻塞）。
func (p *WorkerPool) Submit(task Task) {
	p.tasks <- task
}

// Results 返回结果通道。
func (p *WorkerPool) Results() <-chan Result {
	return p.results
}

// Stop 优雅停止所有 worker。
func (p *WorkerPool) Stop() {
	close(p.stop)
	close(p.tasks)
	p.wg.Wait()
	close(p.results)
}

// RunWithContext 在给定上下文内运行池，直到上下文取消。
func (p *WorkerPool) RunWithContext(ctx context.Context, taskCount int) []Result {
	p.Start()
	go func() {
		<-ctx.Done()
		p.Stop()
	}()
	var out []Result
	count := 0
	for r := range p.results {
		out = append(out, r)
		count++
		if count >= taskCount {
			p.Stop()
		}
	}
	return out
}

func main() {
	pool := NewWorkerPool(5, 20)
	for i := 0; i < 30; i++ {
		pool.Submit(Task{ID: i, Input: fmt.Sprintf("data-%d", i)})
	}
	results := pool.RunWithContext(context.Background(), 30)
	for _, r := range results {
		fmt.Println(r.Output)
	}
}
```

## 测试结束

如果你能滚到这里，说明边界滚动工作正常。
