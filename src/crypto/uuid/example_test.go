// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package uuid_test

import (
    "crypto/uuid"
    "fmt"
)

func ExampleChatIDToUUID() {
    uuid1 := uuid.ChatIDToUUID("12345")
    fmt.Println(uuid1)

    uuid2 := uuid.ChatIDToUUID(12345)
    fmt.Println(uuid2)

    fmt.Println(uuid1 == uuid2)
    // Output:
    // c4104568-18ca-5e18-ac22-69503102d37b
    // c4104568-18ca-5e18-ac22-69503102d37b
    // true
}

func ExampleNewV5() {
    uuid := uuid.NewV5(uuid.NamespaceDNS, []byte("example.com"))
    fmt.Println(uuid.String())
    // Output:
    // cfbff0d1-9375-5685-968c-48ce8b15ae17
}
