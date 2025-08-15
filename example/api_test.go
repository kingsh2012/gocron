package example

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ouqiang/gocron/internal/modules/utils"
)

func TestApiV1HostStore(t *testing.T) {
	t1 := time.Now().Unix()
	apiKey := "aaa"
	apiSecret := "bbb"

	// 1. 构造基础 URL
	u, _ := url.Parse("http://127.0.0.1:5920/api/v1/host/store")

	// 2. 构造 URL 查询参数：time 和 sign
	p := u.Query()
	p.Add("time", strconv.FormatInt(t1, 10))
	signRaw := fmt.Sprintf("%s%d%s%s", apiKey, t1, strings.TrimSpace(u.Path), apiSecret)
	p.Add("sign", utils.Md5(signRaw))
	u.RawQuery = p.Encode()

	// 3. 构造表单数据（即 body 部分，不再是 JSON）
	form := url.Values{}
	form.Add("id", "")          // rpc ip地址
	form.Add("name", "test1")   // rpc 名称
	form.Add("port", "5921")    // 注意：表单值必须是字符串，所以 5921 要转为字符串
	form.Add("alias", "test1")  // rpc 别名
	form.Add("remark", "test1") // rpc 备注

	// 4. 使用 http.PostForm 提交表单（自动设置 Content-Type 为 application/x-www-form-urlencoded）
	resp, err := http.PostForm(u.String(), form)
	if err != nil {
		t.Errorf("HTTP请求错误: %s", err)
		return
	}
	defer resp.Body.Close()

	// 5. 读取响应
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("读取HTTP响应失败: %s", err)
		return
	}

	// 6. 打印响应
	t.Logf("HTTP请求返回值: %s", string(b))
}
