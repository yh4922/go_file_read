# Go 并发模式示例

这是一份演示常见 Go 并发模式的 Markdown 文档，用于测试预览渲染。

## 1. goroutine 与 channel

Go 的并发原语是 goroutine 和 channel。

```go
func worker(id int, jobs <-chan int, results chan<- int) {
    for j := range jobs {
        results <- j * j
    }
}

func main() {
    jobs := make(chan int, 10)
    results := make(chan int, 10)
    for w := 1; w <= 3; w++ {
        go worker(w, jobs, results)
    }
    for j := 1; j <= 9; j++ { jobs <- j }
    close(jobs)
}
```

### 关键点

- `chan<-` 是只写 channel
- `<-chan` 是只读 channel
- close 后 range 会自动退出

## 2. select 多路复用

> select 让一个 goroutine 同时等待多个 channel 操作。

```go
select {
case msg1 := <-c1:
    fmt.Println("received", msg1)
case msg2 := <-c2:
    fmt.Println("received", msg2)
case <-time.After(1 * time.Second):
    fmt.Println("timeout")
}
```

## 3. sync.WaitGroup

| 方法 | 作用 |
|---|---|
| `Add(n)` | 计数器 +n |
| `Done()` | 计数器 -1 |
| `Wait()` | 阻塞直到归零 |

详见 [Go 并发文档](https://golang.org/doc/)。
