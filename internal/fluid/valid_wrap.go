package fluid

import "fmt"

func flattenInErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("校验拒绝")
}
