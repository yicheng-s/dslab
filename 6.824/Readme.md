
# 实验手册：分布式 MapReduce 系统 (WordCount)
![alt text](MapReduce_Struct.png)

## 1. 实验目标
利用 Go 语言实现一个简化的分布式 MapReduce 系统。你需要实现 **Master** 进程（负责任务调度）和 **Worker** 进程（负责处理数据）。通过本实验，你将理解 RPC 通信、并行计算以及基础的任务分配逻辑。

本次实验的目标是通过 `test-mr.sh` 脚本中的 **wc test**。

---

## 2. 核心文件说明
你只需要修改 `src/mr/` 目录下的三个文件：

1.  **`rpc.go`**: 定义 Master 和 Worker 之间的通信协议。
2.  **`master.go`**: 实现 Master 逻辑。管理 Map 任务和 Reduce 任务的状态。
3.  **`worker.go`**: 实现 Worker 逻辑。向 Master 请求任务、执行 Map 或 Reduce 函数、读写文件。

---

## 3. 任务实现指南

### 第一阶段：定义 RPC (`rpc.go`)
Worker 需要通过 RPC 向 Master 申请任务，并报告任务完成。你需要了解：
-   **ExampleArgs / Reply**: 用于申请任务的结构体。
-   **Reply 结构体**中应包含：
    -   任务类型（是 Map 还是 Reduce？或者让 Worker 等待/退出？）。
    -   Map 任务对应的输入文件名。
    -   任务编号（Task ID）。
    -   `nReduce` 参数（Reduce 任务的总数）。

### 第二阶段：实现 Master (`master.go`)
Master 是大脑，它不处理数据，只负责分发任务。
1.  **初始化**：在 `MakeMaster` 函数中，记录所有的输入文件名，并将每个文件视为一个 Map 任务。
2.  **任务分发**：在 RPC 处理函数中，根据当前进度分配 Map 任务。当所有 Map 任务完成后，开始分配 Reduce 任务。
3.  **状态追踪**：使用 `Mutex` 保护共享数据，记录每个任务的状态（未开始、进行中、已完成）。
4.  **结束判定**：在 `Done()` 函数中，当所有 Reduce 任务都显示“已完成”时，返回 `true`，通知 Master 退出。

### 第三阶段：实现 Worker (`worker.go`)
Worker 是体力劳动者，负责执行具体的业务逻辑。
1.  **Map 逻辑**：
    -   从 Master 拿到文件名，读取内容。
    -   调用 `mapf` 函数生成 KV 对。
    -   **关键点**：使用 `ihash(key) % nReduce` 将 KV 对分配到不同的中间文件。
    -   文件名格式建议：`mr-X-Y`（X 是 Map 任务号，Y 是产生的 Reduce 分区号）。
2.  **Reduce 逻辑**：
    -   从 Master 拿到分区号 `Y`。
    -   读取所有名为 `mr-*-Y` 的中间文件。
    -   按 Key 排序后，对每个 Key 调用 `reducef`。
    -   将结果写入 `mr-out-Y`。要求格式为 `%v %v`（参考 `mrsequential.go`）。
3.  **原子性**：为了防止多个进程同时写文件，请先写入临时文件（`ioutil.TempFile`），完成后再重命名（`os.Rename`）。

---

## 5. 如何测试运行

### 自动化测试
直接运行你提供的脚本：
```bash
cd src/main
sh test-mr.sh
```

### 脚本逻辑解析（帮助理解测试过程）：
1.  **预处理**：脚本会先运行 `mrsequential`（串行版本）生成一份标准答案 `mr-correct-wc.txt`。
2.  **启动 Master**：在后台启动 `mrmaster` 并加载所有文本文件。
3.  **启动多个 Worker**：脚本会同时启动 3 个 `mrworker` 进程，模拟分布式并行。
4.  **校验结果**：等待所有进程结束后，脚本会将你生成的 `mr-out-*` 合并排序，并与标准答案对比。

---

## 6. 实验贴士 (Hints)
-   **并行冲突**：Master 的 RPC 处理函数必须加锁 (`mu.Lock()`)，因为 3 个 Worker 会同时请求任务。
-   **文件读写**：
    -   写中间文件建议使用 `json.NewEncoder`。
    -   读中间文件建议使用 `json.NewDecoder`。
-   **等待策略**：如果 Map 任务还没跑完，Worker 请求任务时，Master 可以给它一个“请等待”的信号，让 Worker 调用 `time.Sleep()`。
-   **错误忽略**：如果你在控制台看到类似 `rpc.Register: method "Done" has 1 input parameters` 的报错，请直接忽略。
-   **常用包说明**：`worker.go` 中注释掉了一些可能会用到的包，它们的用途如下：
    -   `encoding/json`: 用于读写 JSON 格式的中间文件。
    -   `os`: 用于文件操作，如打开输入文件、重命名临时文件等。
    -   `io/ioutil`: 用于读取文件内容或创建临时文件。
    -   `sort`: 在 Reduce 任务中，用于对收集到的中间键值对进行排序。

---

## 7. 验收标准
当你运行 `sh test-mr.sh` 看到如下输出时，即代表你成功完成了实验：
```text
*** Starting wc test.
--- wc test: PASS
```
