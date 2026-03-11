package mr

//
// RPC definitions.
//
// remember to capitalize all names.
//

import "os"
import "strconv"

//
// example to show how to declare the arguments
// and reply for an RPC.
//

type ExampleArgs struct {
	X int
}

type ExampleReply struct {
	Y int
}

const (
	Map = 0          // 请求或分配 Map 任务
	Reduce = 1       // 请求或分配 Reduce 任务
	MapFinish = 2    // 报告 Map 任务完成
	ReduceFinish = 3 // 报告 Reduce 任务完成
	Wait = 4         // 让 Worker 等待
	Exit = 5         // 让 Worker 退出
)

// Worker 请求任务时，不需要带任何参数，所以可以是空结构体
// 这里复用了 RequestTaskArgs 用于请求和报告完成
type TaskType int
type RequestTaskArgs struct {
	TaskType  TaskType // 0(Map)用于请求任务, 2/3用于报告完成
	TaskID    int      // 报告完成时的任务 ID
}

// Master 对任务请求的回复
type RequestTaskReply struct {
	MtaskDone	int
	TaskType  TaskType // 分配的任务类型 (Map, Reduce, Wait, Exit)
	TaskID    int      // 任务的唯一 ID
	Filename  string   // Map 任务需要处理的文件名
	NReduce   int      // Reduce 任务的总数
	NMap      int      // Map 任务的总数 (Reduce 任务需要它来定位中间文件)
}

// Cook up a unique-ish UNIX-domain socket name
// in /var/tmp, for the master.
// Can't use the current directory since
// Athena AFS doesn't support UNIX-domain sockets.
func masterSock() string {
	s := "/var/tmp/824-mr-"
	s += strconv.Itoa(os.Getuid())
	return s
}
