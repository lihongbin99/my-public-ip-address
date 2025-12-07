package main

// 每5分钟执行一次（如定时任务），可用time.Tick
import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

var (
	Name          = "mechrevo"
	Ipv4ServerUrl = "http://127.0.0.1:13519"
	Ipv6ServerUrl = "http://[::1]:13519"

	Tick = 5 * time.Minute

	MyIpv4 = ""
	MyIpv6 = ""

	logFile *os.File
	logger  *log.Logger
)

func initLogger() error {
	// 获取可执行文件所在目录
	logFile, err := os.OpenFile("log.txt", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}

	// 创建 logger
	logger = log.New(logFile, "", log.LstdFlags)
	return nil
}

func main() {
	// 初始化日志
	if err := initLogger(); err != nil {
		log.Fatal("初始化日志失败:", err)
	}
	defer logFile.Close()

	for {
		ipv4Url := fmt.Sprintf("%s/put?name=%s", Ipv4ServerUrl, Name)
		ipv6Url := fmt.Sprintf("%s/put?name=%s", Ipv6ServerUrl, Name)

		// 访问/put接口
		if resp, err := http.Get(ipv4Url); err == nil {
			if body, err := io.ReadAll(resp.Body); err == nil {
				myIp := string(body)
				if myIp != MyIpv4 {
					MyIpv4 = myIp
					logger.Println("my ipv4 changed:", MyIpv4)
				}
			}
		}

		if resp, err := http.Get(ipv6Url); err == nil {
			if body, err := io.ReadAll(resp.Body); err == nil {
				myIp := string(body)
				if myIp != MyIpv6 {
					MyIpv6 = myIp
					logger.Println("my ipv6 changed:", MyIpv6)
				}
			}
		}

		// 等待5分钟
		time.Sleep(Tick)
	}

}
