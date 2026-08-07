package main

import (
	"strings"
	"testing"
	"time"
)

func TestCheckDigit(t *testing.T) {
	// 用生成器造一个再验，避免拿真实号码当测试数据
	id, err := Generate("11", time.Date(1990, 5, 20, 0, 0, 0, 0, time.UTC), true)
	if err != nil {
		t.Fatal(err)
	}
	c, err := checkDigit(id[:17])
	if err != nil {
		t.Fatal(err)
	}
	if id[17] != c {
		t.Errorf("生成的校验位对不上: %s", id)
	}
}

func TestGeneratedIsParsable(t *testing.T) {
	for i := 0; i < 50; i++ {
		id, err := Generate("", time.Time{}, i%2 == 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Parse(id); err != nil {
			t.Fatalf("生成的号自己解析不了 %s: %v", id, err)
		}
	}
}

func TestSexFromSequence(t *testing.T) {
	m, err := Generate("31", time.Date(1988, 1, 1, 0, 0, 0, 0, time.UTC), true)
	if err != nil {
		t.Fatal(err)
	}
	mi, err := Parse(m)
	if err != nil {
		t.Fatal(err)
	}
	if !mi.Male {
		t.Error("该是男性")
	}
	f, err := Generate("31", time.Date(1988, 1, 1, 0, 0, 0, 0, time.UTC), false)
	if err != nil {
		t.Fatal(err)
	}
	fi, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Male {
		t.Error("该是女性")
	}
}

func TestParseRejectsBadLength(t *testing.T) {
	if _, err := Parse("11010119900101123"); err == nil {
		t.Fatal("17 位应该报错")
	}
}

func TestParseRejectsBadCheckDigit(t *testing.T) {
	id, _ := Generate("44", time.Date(1995, 3, 3, 0, 0, 0, 0, time.UTC), true)
	// 把校验位改掉
	wrong := id[:17] + "0"
	if id[17] == '0' {
		wrong = id[:17] + "1"
	}
	if _, err := Parse(wrong); err == nil {
		t.Fatal("错误校验位应该被拒")
	}
}

func TestParseRejectsBadProvince(t *testing.T) {
	// 99 不是有效省码，但校验位得算对，否则测不到省码这条分支
	body := "99" + "0101" + "19900101" + "001"
	c, err := checkDigit(body)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(body + string(c)); err == nil {
		t.Fatal("非法省码应该被拒")
	}
}

func TestParseRejectsImpossibleDate(t *testing.T) {
	body := "11" + "0101" + "19901301" + "001" // 13 月
	c, err := checkDigit(body)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(body + string(c)); err == nil {
		t.Fatal("13 月应该被拒")
	}
}

func TestParseAcceptsLowercaseX(t *testing.T) {
	// 找一个校验位是 X 的号，验证小写 x 也认
	var withX string
	for day := 1; day <= 28 && withX == ""; day++ {
		id, err := Generate("11", time.Date(1990, 1, day, 0, 0, 0, 0, time.UTC), true)
		if err != nil {
			t.Fatal(err)
		}
		if id[17] == 'X' {
			withX = id
		}
	}
	if withX == "" {
		t.Skip("这轮没随机出校验位为 X 的号")
	}
	lower := withX[:17] + "x"
	if _, err := Parse(lower); err != nil {
		t.Errorf("小写 x 应该也认: %v", err)
	}
}

func TestNormalizeStripsSpaces(t *testing.T) {
	if got := normalize(" 110 101 199001011234 "); strings.Contains(got, " ") {
		t.Errorf("空格没去干净: %q", got)
	}
}

func TestAgeAt(t *testing.T) {
	birth := time.Date(2000, 6, 15, 0, 0, 0, 0, time.UTC)
	// 生日还没到
	if got := ageAt(birth, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)); got != 25 {
		t.Errorf("生日前该是 25，得到 %d", got)
	}
	// 生日过了
	if got := ageAt(birth, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)); got != 26 {
		t.Errorf("生日后该是 26，得到 %d", got)
	}
}

func TestGenerateRejectsBadProvince(t *testing.T) {
	if _, err := Generate("00", time.Time{}, true); err == nil {
		t.Fatal("非法省码应该报错")
	}
}
