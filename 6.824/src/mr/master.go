package mr

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/rpc"
	"os"
	"sync"
	"time"
)

type Master struct {
	// 你的定义在这里。
	mu          sync.Mutex
	files       []string
	mtask       []int       
	rtask       []int       
	mtime       []time.Time 
	rtime       []time.Time
	nReduce     int
	nMap        int
}

// 你的代码在这里 -- 供 worker 调用的 RPC 处理程序。

// 一个示例 RPC 处理程序。
//
// RPC 参数和回复类型定义在 rpc.go 中。
func (m *Master) Example(args *ExampleArgs, reply *ExampleReply) error {
	fmt.Println("Example")
	reply.Y = args.X + 1
	return nil
}
func (m *Master) AssignTask(args *RequestTaskArgs, reply *RequestTaskReply) error {
	// 你的代码在这里。
	m.mu.Lock()
	defer m.mu.Unlock()
	if args.TaskType < 1 {
		//  提示：分配一个 map 任务
		allMapDone := true
		for i := 0; i < len(m.files); i++ {
			// 提示：查找未分配的 map 任务。你应该在这里检查超时。
			if m.mtask[i] == 0 || (m.mtask[i] == 1 && time.Since(m.mtime[i]) > 10*time.Second) {
				reply.TaskType = Map
				reply.TaskID = i
				reply.Filename = m.files[i]
				reply.NReduce = m.nReduce
				reply.NMap = m.nMap
				// 更新状态为运行中
				m.mtask[i] = 1
				m.mtime[i] = time.Now()
				return nil
			}
			if m.mtask[i] != 2 {
				allMapDone = false
			}
		}			// 提示：等待所有 map 任务完成
		// 如果 Map 还没全完，但也没任务可做（都在运行中），让 Worker 等待
		if !allMapDone {
			reply.TaskType = Wait
			return nil
		}
		// 2. 尝试分配 Reduce 任务 (只有所有 Map 完成后)
		allReduceDone := true
		for i := 0; i < m.nReduce; i++ {
			if m.rtask[i] == 0 || (m.rtask[i] == 1 && time.Since(m.rtime[i]) > 10*time.Second) {
				reply.TaskType = Reduce
				reply.TaskID = i
				reply.NMap = m.nMap
				reply.NReduce = m.nReduce // Reduce 任务可能也需要知道这个
				
				m.rtask[i] = 1
				m.rtime[i] = time.Now()
				return nil
			}
			if m.rtask[i] != 2 {
				allReduceDone = false
			}
		}// 提示：初始化 reduce 任务。你应该在这里检查超时。
		// 3. 所有任务完成，通知退出
		if allReduceDone {
			reply.TaskType = Exit
		} else {
			reply.TaskType = Wait
		}
	} else {
		// 提示：报告已完成的任务
		// 如果 Worker 报告 MapFinish (2)
		if args.TaskType == MapFinish {
			m.mtask[args.TaskID] = 2
		} else if args.TaskType == ReduceFinish {
			// 如果 Worker 报告 ReduceFinish (3)
			m.rtask[args.TaskID] = 2
		}
		// 报告完成后不需要立刻返回任务，Worker 会在下一次循环请求任务
	}

	return nil
}

// 启动一个线程监听来自 worker.go 的 RPC
func (m *Master) server() {
	rpc.Register(m)
	rpc.HandleHTTP()
	//l, e := net.Listen("tcp", ":1234")
	sockname := masterSock()
	os.Remove(sockname)
	l, e := net.Listen("unix", sockname)
	if e != nil {
		log.Fatal("listen error:", e)
	}
	go http.Serve(l, nil)
}

// main/mrmaster.go 定期调用 Done() 以查明
// 整个作业是否已完成。
func (m *Master) Done() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	ret := true
	for i := 0; i < len(m.rtask); i++ {
		if m.rtask[i] != 2 {
			ret = false
			break
		}
	}
	// 确保所有 Map 也完成了 (防御性编程)
	for i := 0; i < len(m.mtask); i++ {
		if m.mtask[i] != 2 {
			ret = false
			break
		}
	}
	return ret
}

// 创建一个 Master。
// Master 需要监听来自 worker.go 的 RPC 调用，并且给worker分配任务。
// main/mrmaster.go 调用此函数。
// nReduce 是要使用的 reduce 任务数。
func MakeMaster(files []string, nReduce int) *Master {
	m := Master{}
	m.files = files
	m.nReduce = nReduce
	m.nMap = len(files) // 初始化 nMap
	// 初始化切片
	m.mtask = make([]int, len(files))
	m.mtime = make([]time.Time, len(files))
	for i := 0; i < len(files); i++ {
		m.mtask[i] = 0 // Idle
	}
	m.rtask = make([]int, nReduce)
	m.rtime = make([]time.Time, nReduce)
	for i := 0; i < nReduce; i++ {
		m.rtask[i] = 0 // Idle
	}
	m.server()
	return &m
}
