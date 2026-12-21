package main

import (
	"bufio"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	url2 "net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// ANSI 颜色代码
const (
	ColorReset = "\033[0m"
	ColorGreen = "\033[32m" // 绿色
	ColorRed   = "\033[31m" // 红色
	ColorBlue  = "\033[34m" // 蓝色
)

const (
	BaiduAPIURL = "https://fanyi-api.baidu.com/api/trans/vip/translate"
)

var (
	AppID     string
	SecretKey string
)

type transItem struct {
	Src string `json:"src"`
	Dst string `json:"dst"`
}

// doTranslate 调用百度翻译 API，返回所有分段结果。
func doTranslate(q string) ([]transItem, error) {
	salt := "1435660288" // 随机数，可以是任意字符串
	sign := generateSign(q, salt)
	escape := url2.QueryEscape(q)

	url := fmt.Sprintf("%s?q=%s&from=en&to=zh&appid=%s&salt=%s&sign=%s", BaiduAPIURL, escape, AppID, salt, sign)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		TransResult []transItem `json:"trans_result"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if len(result.TransResult) == 0 {
		return nil, fmt.Errorf("翻译结果为空")
	}
	return result.TransResult, nil
}

func translate(text string) (string, error) {
	items, err := doTranslate(text)
	if err != nil {
		return "", err
	}
	return items[0].Dst, nil
}

// translateBatch 批量翻译多行，减少 API 调用次数；按长度分块避免 URL 过长。
func translateBatch(lines []string) ([]string, error) {
	out := make([]string, len(lines))
	const maxChunk = 1500
	i := 0
	for i < len(lines) {
		chunk := []string{}
		chunkLen := 0
		start := i
		for i < len(lines) && chunkLen+len(lines[i]) < maxChunk {
			chunk = append(chunk, lines[i])
			chunkLen += len(lines[i]) + 1
			i++
		}
		if len(chunk) == 0 && i < len(lines) {
			chunk = append(chunk, lines[i])
			i++
		}

		items, err := doTranslate(strings.Join(chunk, "\n"))
		if err != nil {
			// 回退到逐行翻译
			for j, l := range chunk {
				t, e := translate(l)
				if e != nil {
					return nil, e
				}
				out[start+j] = t
			}
			continue
		}
		bySrc := map[string]string{}
		for _, it := range items {
			bySrc[strings.TrimSpace(it.Src)] = it.Dst
		}
		for j, l := range chunk {
			if v, ok := bySrc[strings.TrimSpace(l)]; ok {
				out[start+j] = v
			} else {
				t, e := translate(l)
				if e != nil {
					return nil, e
				}
				out[start+j] = t
			}
		}
	}
	return out, nil
}

func generateSign(text string, salt string) string {
	str := fmt.Sprintf("%s%s%s%s", AppID, text, salt, SecretKey)
	hash := md5.Sum([]byte(str))
	return fmt.Sprintf("%x", hash)
}

func getCommandOutput(command string) (string, error) {
	cmd := exec.Command("sh", "-c", command)
	output, err := cmd.CombinedOutput()
	// 去掉 man 等命令的加粗/下划线退格序列（X\bY -> Y）。
	cleaned := regexp.MustCompile(`.\x08`).ReplaceAllString(string(output), "")
	return cleaned, err
}

func printWithColor(line string) {
	// 使用正则表达式匹配 -- 及其后所有内容
	re := regexp.MustCompile(`--.*`)
	line = re.ReplaceAllStringFunc(line, func(s string) string {
		return fmt.Sprintf("%s%s%s", ColorBlue, s, ColorReset)
	})

	// 打印最终的行
	fmt.Printf("%s%s%s\n", ColorGreen, line, ColorReset)
}

func shouldTranslate(line string) bool {
	t := strings.TrimSpace(line)
	if t == "" {
		return false
	}
	// 节标题，如 NAME、SYNOPSIS、DESCRIPTION，保持原文即可。
	if len(t) <= 24 {
		isHeader := true
		for _, r := range t {
			if r != ' ' && !(r >= 'A' && r <= 'Z') {
				isHeader = false
				break
			}
		}
		if isHeader && strings.ContainsAny(t, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
			return false
		}
	}
	// 符号密集的行（关键字/语法列表），翻译只会产生垃圾。
	if strings.ContainsAny(t, "!%@[]{}<>|&*^~`") {
		return false
	}
	// 逗号分隔的标识符列表（如 man 页关键字列表），翻译无意义。
	parts := strings.Split(t, ",")
	if len(parts) >= 3 {
		allShort := true
		for _, part := range parts {
			p := strings.TrimSpace(part)
			if p == "" {
				continue
			}
			if strings.Contains(p, " ") || len(p) > 12 {
				allShort = false
				break
			}
		}
		if allShort {
			return false
		}
	}

	// 字母太少，说明不是可翻译的句子。
	letters := 0
	for _, r := range t {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			letters++
		}
	}
	if letters < 4 {
		return false
	}
	return true
}

func normalizePunct(s string) string {
	repl := []struct{ old, new string }{
		{"，", ","},
		{"；", ";"},
		{"：", ":"},
		{"。", "."},
		{"！", "!"},
		{"？", "?"},
		{"（", "("},
		{"）", ")"},
		{"、", ","},
	}
	for _, r := range repl {
		s = strings.ReplaceAll(s, r.old, r.new)
	}
	return s
}

func main() {
	args := os.Args[1:] // 获取命令行参数
	if len(args) < 1 {
		fmt.Println("请提供要执行的命令.")
		return
	}

	AppID = os.Getenv("APPID")
	SecretKey = os.Getenv("SECRETKEY")
	if AppID == "" || SecretKey == "" {
		fmt.Println("APPID和SECRETKEY未设置")
		return
	}

	command := strings.Join(args, " ") // 组合成完整命令

	output, err := getCommandOutput(command)
	if err != nil {
		fmt.Printf("命令执行错误: %s\n", err)
		return
	}

	lines := strings.Split(output, "\n")

	// 是否输出到终端（用于决定是否分页等待）。
	isTTY := false
	if fi, err := os.Stdout.Stat(); err == nil {
		isTTY = (fi.Mode() & os.ModeCharDevice) != 0
	}

	pageSize := 24
	totalPages := (len(lines) + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}

	page := 0
	i := 0
	for i < len(lines) {
		page++
		end := i + pageSize
		if end > len(lines) {
			end = len(lines)
		}
		pageLines := lines[i:end]

		// 批量翻译当前页的可翻译行。
		translatable := []string{}
		transIdx := []int{}
		for j, line := range pageLines {
			if strings.TrimSpace(line) == "" {
				continue
			}
			if shouldTranslate(line) {
				translatable = append(translatable, line)
				transIdx = append(transIdx, j)
			}
		}
		translatedMap := map[int]string{}
		if len(translatable) > 0 {
			res, err := translateBatch(translatable)
			if err != nil {
				fmt.Println("翻译错误:", err)
			} else {
				for j, idx := range transIdx {
					translatedMap[idx] = res[j]
				}
			}
		}

		// 打印当前页。
		for j, line := range pageLines {
			if strings.TrimSpace(line) == "" {
				continue
			}
			printWithColor(line)
			leadingSpaces := strings.Repeat(" ", len(line)-len(strings.TrimLeft(line, " ")))
			if !shouldTranslate(line) {
				continue
			}
			translated, ok := translatedMap[j]
			if !ok {
				t, err := translate(line)
				if err != nil {
					fmt.Println("翻译错误:", err)
					continue
				}
				translated = t
			}
			translated = normalizePunct(translated)
			fmt.Printf("%s%s%s%s\n", leadingSpaces, ColorRed, translated, ColorReset)
		}

		i = end
		// 终端输出时，分页等待用户翻页。
		if isTTY && i < len(lines) {
			fmt.Printf("\n-- 第 %d/%d 页，按回车继续 --", page, totalPages)
			reader := bufio.NewReader(os.Stdin)
			reader.ReadString('\n')
			fmt.Print("\033[2K\r")
		}
	}
}
