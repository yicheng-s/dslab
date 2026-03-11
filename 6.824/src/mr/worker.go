package mr

import "fmt"
import "log"
import "net/rpc"
import "hash/fnv"
import "encoding/json"
import (
    // 添加缺失的导入
    "os"
    "io/ioutil"
	"sort"
    "time"
)

//
// Map 函数返回 KeyValue 切片。
//
type KeyValue struct {
	Key   string
	Value string
}

type ByKey []KeyValue
// 用于按键排序。
func (a ByKey) Len() int           { return len(a) }
func (a ByKey) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByKey) Less(i, j int) bool { return a[i].Key < a[j].Key }

//
// 使用 ihash(key) % NReduce 为每个由 Map 发出的 KeyValue
// 选择 reduce 任务编号，使用时需要mod NReduce。
//
func ihash(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() & 0x7fffffff)
}


//
// main/mrworker.go 调用此函数。
//
func Worker(mapf func(string, string) []KeyValue,
	reducef func(string, []string) string) {

	// 在这里实现你的 worker。

	// 取消注释以发送示例 RPC 到 master。
	// CallExample()

	// 提示：循环从 master 请求并处理任务
	for {
		args := RequestTaskArgs{}
		args.TaskType = 0 // 0 代表请求任务
		
		// 这里的 RequestTask 只是一个包装函数，实际会调用 Master.AssignTask
		reply := RequestTask(args)
		
		// 提示：根据 reply.TaskType 处理不同类型的任务
		if reply.TaskType == Map { // 0: Map
			// 提示：处理 map 任务。

			// 第一步，读取输入文件
			file, err := os.Open(reply.Filename)
			if err != nil {
				log.Fatalf("cannot open %v", reply.Filename)
			}
			content, err := ioutil.ReadAll(file)
			if err != nil {
				log.Fatalf("cannot read %v", reply.Filename)
			}
			file.Close()

			// 第二步，调用 mapf()。收集中间 KeyValue 对
			kva := mapf(reply.Filename, string(content))

			// 最后，将中间 KeyValue 对分区到 nReduce 个中间文件中。
			// 准备临时文件
			encoders := make([]*json.Encoder, reply.NReduce)
			tempFiles := make([]*os.File, reply.NReduce)
			
			for i := 0; i < reply.NReduce; i++ {
				tmpFile, err := ioutil.TempFile("", "mr-tmp-")
				if err != nil {
					log.Fatal(err)
				}
				tempFiles[i] = tmpFile
				encoders[i] = json.NewEncoder(tmpFile)
			}

			// 写入 KV
			for _, kv := range kva {
				idx := ihash(kv.Key) % reply.NReduce
				encoders[idx].Encode(&kv)
			}

			// 关闭并重命名
			for i := 0; i < reply.NReduce; i++ {
				tempFiles[i].Close()
				finalName := fmt.Sprintf("mr-%d-%d", reply.TaskID, i)
				os.Rename(tempFiles[i].Name(), finalName)
			}

			// 完成 map 任务后，向 master 请求新任务 (这里其实是报告完成)
			// 我们需要显式调用 RPC 报告完成
			reportArgs := RequestTaskArgs{
				TaskType: MapFinish, // 2: MapFinish
				TaskID:   reply.TaskID,
			}
			call("Master.AssignTask", &reportArgs, &RequestTaskReply{})

		} else if reply.TaskType == Reduce { // 1: Reduce
			// 提示：处理 reduce 任务

			// 第一步，读取此 reduce 任务的中间文件。
			intermediate := []KeyValue{}
			for i := 0; i < reply.NMap; i++ {
				filename := fmt.Sprintf("mr-%d-%d", i, reply.TaskID)
				file, err := os.Open(filename)
				if err != nil {
					// 某个 map 任务可能没有产生该分区的数据，跳过
					continue 
				}
				dec := json.NewDecoder(file)
				for {
					var kv KeyValue
					if err := dec.Decode(&kv); err != nil {
						break
					}
					intermediate = append(intermediate, kv)
				}
				file.Close()
			}

			// 然后，按键对中间 KeyValue 对进行排序
			sort.Sort(ByKey(intermediate))

			// 对每个键调用 reducef() 以获取输出值。
			oname := fmt.Sprintf("mr-out-%d", reply.TaskID)
			ofile, _ := os.Create(oname)

			i := 0
			for i < len(intermediate) {
				j := i + 1
				for j < len(intermediate) && intermediate[j].Key == intermediate[i].Key {
					j++
				}
				values := []string{}
				for k := i; k < j; k++ {
					values = append(values, intermediate[k].Value)
				}
				output := reducef(intermediate[i].Key, values)

				// 最后，将输出写入最终输出文件。
				fmt.Fprintf(ofile, "%v %v\n", intermediate[i].Key, output)

				i = j
			}
			ofile.Close()

			// 完成 reduce 任务后，报告完成
			reportArgs := RequestTaskArgs{
				TaskType: ReduceFinish, // 3: ReduceFinish
				TaskID:   reply.TaskID,
			}
			call("Master.AssignTask", &reportArgs, &RequestTaskReply{})

		} else if reply.TaskType == Wait { // 4: Wait
			time.Sleep(time.Second)
		} else if reply.TaskType == Exit { // 5: Exit
			return
		} else {
			// 未知类型或连接失败，稍作等待或退出
			time.Sleep(time.Second)
		}
	}
}


func RequestTask(args RequestTaskArgs) RequestTaskReply {
	// 提示：调用 RPC 方法 "Master.AssignTask"
	reply := RequestTaskReply{}
	ok := call("Master.AssignTask", &args, &reply)
	if !ok {
		// 如果 RPC 失败（例如 Master 退出了），我们假定任务结束
		reply.TaskType = Exit 
	}
	return reply
}

//
// 演示如何向 master 发起 RPC 调用的示例函数。
//
// RPC 参数和回复类型定义在 rpc.go 中。
//
func CallExample() {

	// 声明一个参数结构体。
	args := ExampleArgs{}

	// 填充参数。
	args.X = 99

	// 声明一个回复结构体。
	reply := ExampleReply{}

	// 发送 RPC 请求，等待回复。
	call("Master.Example", &args, &reply)

	// reply.Y 应该是 100。
	fmt.Printf("reply.Y %v\n", reply.Y)
}

//
// 向 master 发送 RPC 请求，等待响应。
// 通常返回 true。
// 如果出错则返回 false。
//
func call(rpcname string, args interface{}, reply interface{}) bool {
	// c, err := rpc.DialHTTP("tcp", "127.0.0.1"+":1234")
	sockname := masterSock()
	c, err := rpc.DialHTTP("unix", sockname)
	if err != nil {
		log.Fatal("dialing:", err)
	}
	defer c.Close()

	err = c.Call(rpcname, args, reply)
	if err == nil {
		return true
	}

	fmt.Println(err)
	return false
}
