// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package uuid

import (
    "fmt"
    "regexp"
    "testing"
)

func TestUUIDString(t *testing.T) {
    uuid := UUID{0x6b, 0xa7, 0xb8, 0x10, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
    want := "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
    got := uuid.String()
    if got != want {
        t.Errorf("UUID.String() = %q, want %q", got, want)
    }
}

func TestNewV5(t *testing.T) {
    tests := []struct {
        name      string
        namespace UUID
        data      string
        want      string
    }{
        {
            name:      "DNS namespace with example.com",
            namespace: NamespaceDNS,
            data:      "example.com",
            want:      "cfbff0d1-9375-5685-968c-48ce8b15ae17",
        },
        {
            name:      "URL namespace with http://example.com",
            namespace: NamespaceURL,
            data:      "http://example.com",
            want:      "8c9ddcb0-8084-5a7f-a988-1095ab18b5df",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := NewV5(tt.namespace, []byte(tt.data))
            gotStr := got.String()
            if gotStr != tt.want {
                t.Errorf("NewV5() = %q, want %q", gotStr, tt.want)
            }

            if got[6]>>4 != 5 {
                t.Errorf("UUID version = %d, want 5", got[6]>>4)
            }

            variant := got[8] >> 6
            if variant != 2 {
                t.Errorf("UUID variant = %d, want 2", variant)
            }
        })
    }
}

func TestChatIDToUUID(t *testing.T) {
    uuidRegex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

    tests := []struct {
        name   string
        chatID interface{}
    }{
        {"string chat_id", "12345"},
        {"int chat_id", 12345},
        {"int64 chat_id", int64(12345)},
        {"int32 chat_id", int32(12345)},
        {"uint chat_id", uint(12345)},
        {"uint64 chat_id", uint64(12345)},
        {"uint32 chat_id", uint32(12345)},
        {"large int64", int64(9223372036854775807)},
        {"negative int", -12345},
        {"empty string", ""},
        {"special chars", "chat_id_!@#$%"},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            uuid := ChatIDToUUID(tt.chatID)

            if !uuidRegex.MatchString(uuid) {
                t.Errorf("ChatIDToUUID(%v) = %q, does not match UUID v5 format", tt.chatID, uuid)
            }

            if uuid[14] != '5' {
                t.Errorf("ChatIDToUUID(%v) version bit = %c, want 5", tt.chatID, uuid[14])
            }
        })
    }
}

func TestChatIDToUUIDDeterministic(t *testing.T) {
    testCases := []struct {
        name    string
        chatID1 interface{}
        chatID2 interface{}
        same    bool
    }{
        {"same string", "12345", "12345", true},
        {"same int", 12345, 12345, true},
        {"string and int equivalent", "12345", 12345, true},
        {"int64 and int equivalent", int64(12345), 12345, true},
        {"different strings", "12345", "54321", false},
        {"different ints", 12345, 54321, false},
        {"different values", "abc", 123, false},
    }

    for _, tc := range testCases {
        t.Run(tc.name, func(t *testing.T) {
            uuid1 := ChatIDToUUID(tc.chatID1)
            uuid2 := ChatIDToUUID(tc.chatID2)

            if tc.same {
                if uuid1 != uuid2 {
                    t.Errorf("ChatIDToUUID(%v) = %q, ChatIDToUUID(%v) = %q, expected same", tc.chatID1, uuid1, tc.chatID2, uuid2)
                }
            } else {
                if uuid1 == uuid2 {
                    t.Errorf("ChatIDToUUID(%v) = %q, ChatIDToUUID(%v) = %q, expected different", tc.chatID1, uuid1, tc.chatID2, uuid2)
                }
            }
        })
    }
}

func TestChatIDToUUIDConsistency(t *testing.T) {
    chatID := "test_chat_123"
    firstCall := ChatIDToUUID(chatID)

    for i := 0; i < 100; i++ {
        uuid := ChatIDToUUID(chatID)
        if uuid != firstCall {
            t.Errorf("Call %d: ChatIDToUUID(%q) = %q, want %q (not deterministic)", i+1, chatID, uuid, firstCall)
        }
    }
}

func TestChatIDToUUIDUniqueness(t *testing.T) {
    seen := make(map[string]string)
    chatIDs := []struct {
        id       interface{}
        expected string
    }{
        {"alice", ""},
        {"bob", ""},
        {"charlie", ""},
        {"chat_123", ""},
        {"chat_456", ""},
        {int64(999999999), ""},
    }

    for _, tc := range chatIDs {
        uuid := ChatIDToUUID(tc.id)
        
        if prevID, exists := seen[uuid]; exists {
            t.Errorf("Collision: ChatIDToUUID(%v) and ChatIDToUUID(%v) both produced %q", prevID, tc.id, uuid)
        }
        seen[uuid] = fmt.Sprintf("%v", tc.id)
    }
}

func BenchmarkChatIDToUUID(b *testing.B) {
    chatID := "benchmark_chat_12345"
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _ = ChatIDToUUID(chatID)
    }
}

func BenchmarkChatIDToUUIDInt(b *testing.B) {
    chatID := 1234567890
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _ = ChatIDToUUID(chatID)
    }
}

func BenchmarkNewV5(b *testing.B) {
    name := []byte("benchmark_test")
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _ = NewV5(NamespaceChat, name)
    }
}
