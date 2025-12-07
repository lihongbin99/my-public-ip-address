package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"strings"
)

var (
	NameToIpMap = make(map[string]string)
)

func main() {
	http.HandleFunc("/put", func(w http.ResponseWriter, r *http.Request) {
		// 获取客户端ip
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		// 获取客户端名称
		name := r.URL.Query().Get("name")

		// 判断ip是IPv6还是IPv4
		if strings.Contains(ip, ":") {
			name += " [IPv6]"
		} else {
			name += " [IPv4]"
		}

		// 将客户端名称和Ip地址保存到NameToIpMap
		NameToIpMap[name] = ip
		log.Printf("put: %s %s", name, ip)

		// 将客户端名称和Ip地址发送给客户端
		w.Write([]byte(ip))
	})

	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		// 返回NameToIpMap
		json.NewEncoder(w).Encode(NameToIpMap)
	})

	http.ListenAndServe(":13519", nil)
}
