package cli

import "fmt"

// FailMessage 把底层 error 包装成面向用户的错误文案。
// verb 例如 "drop"、"check"，结果形如 "drop 失败：……"。
func FailMessage(verb string, err error) string {
	return fmt.Sprintf("%s 失败：%v", verb, err)
}

// InvalidInputMessage 把输入类 error 标记为「非法输入」文案。
// 非法输入与求解失败在 CLI 上都写入 stderr 并以非零退出，但
// 文案区分两者，便于用户区分「改数据」与「改程序」。
func InvalidInputMessage(err error) string {
	return "非法输入：" + err.Error()
}

// ExitCodeFromError 统一 CLI 退出码：任何 error 都以 1 退出。
func ExitCodeFromError(err error) int {
	if err == nil {
		return 0
	}
	return 1
}
