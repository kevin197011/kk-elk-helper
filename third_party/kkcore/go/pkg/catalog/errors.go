// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package catalog

import "fmt"

func ErrUnsupportedMethod(method string) error {
	return fmt.Errorf("unsupported HTTP method: %s", method)
}
