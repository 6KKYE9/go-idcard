package main

import (
	"bufio"
	"crypto/rand"
	"flag"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"
)

// GB 11643-1999 的加权因子和校验码表
var weights = [17]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
var checkChars = [11]byte{'1', '0', 'X', '9', '8', '7', '6', '5', '4', '3', '2'}

// 省级行政区码，用于粗判前两位是否合法
var provinces = map[string]string{
	"11": "北京", "12": "天津", "13": "河北", "14": "山西", "15": "内蒙古",
	"21": "辽宁", "22": "吉林", "23": "黑龙江",
	"31": "上海", "32": "江苏", "33": "浙江", "34": "安徽", "35": "福建", "36": "江西", "37": "山东",
	"41": "河南", "42": "湖北", "43": "湖南", "44": "广东", "45": "广西", "46": "海南",
	"50": "重庆", "51": "四川", "52": "贵州", "53": "云南", "54": "西藏",
	"61": "陕西", "62": "甘肃", "63": "青海", "64": "宁夏", "65": "新疆",
	"71": "台湾", "81": "香港", "82": "澳门", "91": "国外",
}

type Info struct {
	Raw      string
	Province string
	Birthday time.Time
	Male     bool
	Age      int
	Check    byte
}

func checkDigit(first17 string) (byte, error) {
	if len(first17) != 17 {
		return 0, fmt.Errorf("前 17 位长度不对")
	}
	sum := 0
	for i := 0; i < 17; i++ {
		c := first17[i]
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("第 %d 位不是数字", i+1)
		}
		sum += int(c-'0') * weights[i]
	}
	return checkChars[sum%11], nil
}

func normalize(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, " ", ""))
	return strings.ToUpper(s)
}

func Parse(s string) (*Info, error) {
	s = normalize(s)
	if len(s) != 18 {
		return nil, fmt.Errorf("长度应为 18 位，实际 %d 位", len(s))
	}
	want, err := checkDigit(s[:17])
	if err != nil {
		return nil, err
	}
	if s[17] != want {
		return nil, fmt.Errorf("校验位不对，应为 %c", want)
	}
	prov, ok := provinces[s[:2]]
	if !ok {
		return nil, fmt.Errorf("省级编码 %s 不存在", s[:2])
	}
	birth, err := time.Parse("20060102", s[6:14])
	if err != nil {
		return nil, fmt.Errorf("出生日期 %s 不合法", s[6:14])
	}
	now := time.Now()
	if birth.After(now) {
		return nil, fmt.Errorf("出生日期在未来")
	}
	seq, _ := strconv.Atoi(s[16:17])
	return &Info{
		Raw:      s,
		Province: prov,
		Birthday: birth,
		Male:     seq%2 == 1,
		Age:      ageAt(birth, now),
		Check:    s[17],
	}, nil
}

// 生日没到的当年不算一岁
func ageAt(birth, now time.Time) int {
	age := now.Year() - birth.Year()
	if now.YearDay() < birth.YearDay() {
		age--
	}
	if age < 0 {
		age = 0
	}
	return age
}

func randInt(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		// crypto/rand 基本不会失败，真失败了也别静默给个固定值
		panic(err)
	}
	return int(v.Int64())
}

var provinceCodes = func() []string {
	out := make([]string, 0, len(provinces))
	for k := range provinces {
		out = append(out, k)
	}
	return out
}()

// 造一个校验位正确的测试号。仅供填表单用，不对应任何真人
func Generate(province string, birth time.Time, male bool) (string, error) {
	if province == "" {
		province = provinceCodes[randInt(len(provinceCodes))]
	}
	if _, ok := provinces[province]; !ok {
		return "", fmt.Errorf("省级编码 %s 不存在", province)
	}
	if birth.IsZero() {
		// 18 到 60 岁之间随便挑一天
		days := randInt(42 * 365)
		birth = time.Now().AddDate(-60, 0, days)
	}
	city := fmt.Sprintf("%02d%02d", 1+randInt(20), 1+randInt(20))
	seq := randInt(500)*2 + boolToInt(male)
	body := fmt.Sprintf("%s%s%s%03d", province, city, birth.Format("20060102"), seq)
	c, err := checkDigit(body)
	if err != nil {
		return "", err
	}
	return body + string(c), nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func describe(i *Info) string {
	sex := "女"
	if i.Male {
		sex = "男"
	}
	return fmt.Sprintf("%s\n  归属  %s\n  生日  %s\n  性别  %s\n  年龄  %d",
		i.Raw, i.Province, i.Birthday.Format("2006-01-02"), sex, i.Age)
}

func run() error {
	gen := flag.Int("gen", 0, "生成几个测试号")
	prov := flag.String("p", "", "生成时指定省级编码，如 11")
	female := flag.Bool("female", false, "生成女性号码")
	quiet := flag.Bool("q", false, "只输出合法/不合法")
	flag.Parse()

	if *gen > 0 {
		for i := 0; i < *gen; i++ {
			id, err := Generate(*prov, time.Time{}, !*female)
			if err != nil {
				return err
			}
			fmt.Println(id)
		}
		return nil
	}

	args := flag.Args()
	if len(args) == 0 {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			if line := strings.TrimSpace(sc.Text()); line != "" {
				args = append(args, line)
			}
		}
		if err := sc.Err(); err != nil {
			return err
		}
	}
	if len(args) == 0 {
		return fmt.Errorf("用法: go-idcard 身份证号...  或  go-idcard -gen 5")
	}

	bad := 0
	for _, a := range args {
		info, err := Parse(a)
		if err != nil {
			bad++
			if *quiet {
				fmt.Printf("%s 不合法\n", a)
			} else {
				fmt.Printf("%s\n  不合法: %v\n", a, err)
			}
			continue
		}
		if *quiet {
			fmt.Printf("%s 合法\n", a)
		} else {
			fmt.Println(describe(info))
		}
	}
	if bad > 0 {
		os.Exit(1)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
