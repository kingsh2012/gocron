// Command gocron-node
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/ouqiang/gocron/internal/modules/rpc/auth"
	"github.com/ouqiang/gocron/internal/modules/rpc/server"
	"github.com/ouqiang/gocron/internal/modules/utils"
	"github.com/ouqiang/goutil"
	log "github.com/sirupsen/logrus"
)

var (
	AppVersion, BuildDate, GitCommit string
)

// 注册节点到服务端
func registerNode(serverAddr, apiKey, apiSecret, nodeIp, nodeName, nodePort string) error {
	t1 := time.Now().Unix()

	// 1. 构造基础 URL
	u, err := url.Parse(fmt.Sprintf("%s/api/v1/host/store", serverAddr))
	if err != nil {
		return err
	}

	// 2. 构造 URL 查询参数：time 和 sign
	p := u.Query()
	p.Add("time", strconv.FormatInt(t1, 10))
	signRaw := fmt.Sprintf("%s%d%s%s", apiKey, t1, strings.TrimSpace(u.Path), apiSecret)
	p.Add("sign", utils.Md5(signRaw))
	u.RawQuery = p.Encode()

	// 3. 构造表单数据
	form := url.Values{}
	form.Add("id", "")           // 新增时id为空
	form.Add("name", nodeIp)     // 主机地址
	form.Add("port", nodePort)   // 端口
	form.Add("alias", nodeName)  // 节点别名
	form.Add("remark", "自动注册节点") // 备注

	// 4. 发送请求
	resp, err := http.PostForm(u.String(), form)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 5. 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	log.Debugf("注册节点响应: %s", string(body))
	return nil
}

func main() {
	var serverAddr string
	var listenAddr string
	var allowRoot bool
	var version bool
	var CAFile string
	var certFile string
	var keyFile string
	var enableTLS bool
	var logLevel string
	var registerName string
	var registerToken string
	var registerIp string

	flag.BoolVar(&allowRoot, "allow-root", false, "./gocron-node -allow-root")
	flag.StringVar(&serverAddr, "s", "http://127.0.0.1:5920", "./gocron-node -s [http://domain:port]")
	flag.StringVar(&listenAddr, "l", "0.0.0.0:5921", "./gocron-node -l ip:port")
	flag.BoolVar(&version, "v", false, "./gocron-node -v")
	flag.BoolVar(&enableTLS, "enable-tls", false, "./gocron-node -enable-tls")
	flag.StringVar(&CAFile, "ca-file", "", "./gocron-node -ca-file path")
	flag.StringVar(&certFile, "cert-file", "", "./gocron-node -cert-file path")
	flag.StringVar(&keyFile, "key-file", "", "./gocron-node -key-file path")
	flag.StringVar(&logLevel, "log-level", "info", "-log-level error")
	flag.StringVar(&registerName, "register-name", "", "./gocron-node -register-name xxxx")
	flag.StringVar(&registerToken, "register-token", "", "./gocron-node -register-token [key]:[secret]")
	flag.StringVar(&registerIp, "register-ip", "", "./gocron-node -register-ip ip:port")
	flag.Parse()

	level, err := log.ParseLevel(logLevel)
	if err != nil {
		log.Fatal(err)
	}
	log.SetLevel(level)

	if version {
		goutil.PrintAppVersion(AppVersion, GitCommit, BuildDate)
		return
	}

	if len(registerName) == 0 {
		registerName, _ = os.Hostname()
	}

	if enableTLS {
		if !utils.FileExist(CAFile) {
			log.Fatalf("failed to read ca cert file: %s", CAFile)
		}
		if !utils.FileExist(certFile) {
			log.Fatalf("failed to read server cert file: %s", certFile)
			return
		}
		if !utils.FileExist(keyFile) {
			log.Fatalf("failed to read server key file: %s", keyFile)
			return
		}
	}

	certificate := auth.Certificate{
		CAFile:   strings.TrimSpace(CAFile),
		CertFile: strings.TrimSpace(certFile),
		KeyFile:  strings.TrimSpace(keyFile),
	}

	if runtime.GOOS != "windows" && os.Getuid() == 0 && !allowRoot {
		log.Fatal("Do not run gocron-node as root user")
		return
	}

	log.Printf("gocron-node start...")

	// 自动注册节点
	if registerToken != "" {
		log.Printf("尝试自动注册节点到服务端:[%s]", serverAddr)
		log.Printf("节点名称:[%s]", registerName)

		s := strings.Split(registerToken, ":")
		if len(s) < 2 {
			log.Fatal("自动注册节点失败: 密钥格式错误")
		}

		// 提取listen地址中的主机名和端口
		listenParts := strings.Split(registerIp, ":")
		nodeIp := listenParts[0]
		nodePort := "5921"
		if len(listenParts) > 1 {
			nodePort = listenParts[1]
		}

		if err := registerNode(serverAddr, s[0], s[1], nodeIp, registerName, nodePort); err != nil {
			log.Warnf("节点自动注册失败: %s", err)
		} else {
			log.Printf("节点自动注册成功")
		}
	}

	server.Start(listenAddr, enableTLS, certificate)
}
