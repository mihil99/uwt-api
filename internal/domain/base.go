package domain

import (
	// "fmt"
	// "strconv"
	"fmt"
	"strconv"
	"time"

	"github.com/c2h5oh/hide"
	// "github.com/c2h5oh/hide"
)

type TimeStamps struct {
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

// func (id Id) MarshalJSON() ([]byte, error) {
// 	fmt.Println("here")
// 	return []byte(string(hide.Default.Uint64Obfuscate(uint64(id)))), nil
// }

// func (id Id) UnmarshalJSON(data []byte) error {
// 	decoded := hide.Default.Uint64Deobfuscate(uint64(id))
// 	id = Id(decoded)
// 	fmt.Println("here")
// 	return nil
// }

// func (id Id) MarshalJSON() ([]byte, error) {
// 	obfuscated := hide.Default.Uint64Obfuscate(uint64(id))
// 	fmt.Println("here")
// 	return []byte(fmt.Sprintf(`"%s"`, obfuscated)), nil
// }

// func (id *Id) UnmarshalJSON(data []byte) error {
// 	fmt.Println("here")
// 	// Remove quotes from JSON string
// 	str := string(data)
// 	if len(str) >= 2 && str[0] == '"' && str[len(str)-1] == '"' {
// 		str = str[1 : len(str)-1]
// 	}

// 	i, _ := strconv.Atoi(str)
// 	decoded := hide.Default.Uint64Deobfuscate(uint64(i))
// 	*id = Id(decoded)
// 	return nil
// }

// func (id Id) MarshalJSON() ([]byte, error) {
// 	obfuscated := hide.Default.Uint64Obfuscate(uint64(id))
// 	fmt.Println("here")
// 	return []byte(fmt.Sprintf(`%d`, obfuscated)), nil
// }

// func (id *Id) UnmarshalJSON(data []byte) error {
// 	fmt.Println("here")
// 	str := string(data)
// 	decoded, err := strconv.ParseUint(str, 10, 64)
// 	if err != nil {
// 		return err
// 	}
// 	deobfuscated := hide.Default.Uint64Deobfuscate(decoded)
// 	*id = Id(deobfuscated)
// 	return nil
// }

type Id uint64

func (id Id) MarshalJSON() ([]byte, error) {
	obfuscated := hide.Default.Uint64Obfuscate(uint64(id))
	return []byte(fmt.Sprintf(`%d`, obfuscated)), nil
}

func (id *Id) UnmarshalJSON(data []byte) error {
	str := string(data)
	decoded, err := strconv.ParseUint(str, 10, 64)
	if err != nil {
		return err
	}
	deobfuscated := hide.Default.Uint64Deobfuscate(decoded)
	*id = Id(deobfuscated)
	return nil
}

// For URI binding (this is what Gin uses!)
func (id *Id) UnmarshalParam(param string) error {
	fmt.Println("UnmarshalParam called:", param)
	decoded, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		return err
	}
	deobfuscated := hide.Default.Uint64Deobfuscate(decoded)
	*id = Id(deobfuscated)
	return nil
}
