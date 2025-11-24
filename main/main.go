package main

import (
	"fmt"
	"runtime"
)

func init() {
	fmt.Printf("CPU数量：%v\n", runtime.NumCPU())
	runtime.GOMAXPROCS(runtime.NumCPU())
}
func main() {
	fmt.Printf("GOROOT目录：%v\n", runtime.GOROOT())
	fmt.Printf("当前系统：%v\n", runtime.GOOS)

	go func() {
		for i := 0; i < 1000; i++ {
			fmt.Println("goroutine")
		}
	}()
	for i := 0; i < 4; i++ {
		runtime.Gosched()
		fmt.Println("practice")
	}

}

//runtime.Goexit() //结束goroutine，但是defer还是会执行
