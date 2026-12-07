// Путь: server/Internal/lib/invoice/parser.go
//
// Установка зависимости:  go get github.com/ledongthuc/pdf
package invoice

import (
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"server/Internal/models"

	"github.com/ledongthuc/pdf"
)

var ErrNoItems = errors.New("в накладной не найдено ни одной товарной позиции")

// ValidationError — в накладной не хватает обязательных данных.
type ValidationError struct {
	Problems []string
}

func (e *ValidationError) Error() string {
	return "накладная не прошла проверку: " + strings.Join(e.Problems, "; ")
}

var (
	indexRe = regexp.MustCompile(`^\d{1,3}[.)]?$`)

	units = map[string]bool{
		"шт": true, "кг": true, "г": true, "л": true, "мл": true, "м": true,
		"уп": true, "упак": true, "компл": true, "пар": true, "рул": true,
		"pcs": true, "pc": true, "kg": true,
	}

	// строки, которые точно не являются товарами
	skipWords = []string{
		"итого", "всего", "накладная", "поставщик", "покупатель", "наименование",
		"инн", "кпп", "ндс", "сумма", "отпуск", "получил", "подпись", "дата",
	}
)

// Parse читает PDF и возвращает товарные позиции.
// Ошибка *ValidationError — если нет обязательных данных (наименование товара).
func Parse(r io.ReaderAt, size int64) ([]models.InvoiceItem, error) {
	reader, err := pdf.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть PDF: %w", err)
	}

	var (
		items    []models.InvoiceItem
		problems []string
	)

	for p := 1; p <= reader.NumPage(); p++ {
		page := reader.Page(p)
		if page.V.IsNull() {
			continue
		}
		rows, err := page.GetTextByRow()
		if err != nil {
			return nil, fmt.Errorf("страница %d: не удалось прочитать текст: %w", p, err)
		}

		for _, row := range rows {
			var parts []string
			for _, t := range row.Content {
				parts = append(parts, t.S)
			}
			line := strings.TrimSpace(strings.Join(parts, " "))
			if line == "" {
				continue
			}

			item, problem, ok := parseLine(line)
			if problem != "" {
				problems = append(problems, fmt.Sprintf("стр. %d: %s", p, problem))
			}
			if ok {
				items = append(items, item)
			}
		}
	}

	if len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}
	if len(items) == 0 {
		return nil, ErrNoItems
	}
	return items, nil
}

// parseLine разбирает одну строку таблицы:
// [№] Наименование [ед.] Кол-во [Цена] [Сумма]
// ok=false, problem="" — строка просто не товарная (заголовок, итого и т.п.).
func parseLine(line string) (item models.InvoiceItem, problem string, ok bool) {
	lower := strings.ToLower(line)
	for _, w := range skipWords {
		if strings.Contains(lower, w) {
			return item, "", false
		}
	}

	tokens := strings.Fields(line)
	hasIndex := false
	if len(tokens) > 1 && indexRe.MatchString(tokens[0]) && hasLetter(tokens[1]) {
		tokens = tokens[1:]
		hasIndex = true
	}

	// Наименование — всё до первой единицы измерения или первого числа.
	nameEnd := len(tokens)
	for i, t := range tokens {
		if i == 0 {
			continue
		}
		if units[strings.ToLower(strings.TrimSuffix(t, "."))] || isNumber(t) {
			nameEnd = i
			break
		}
	}
	name := strings.Join(tokens[:nameEnd], " ")
	rest := tokens[nameEnd:]

	if len(rest) > 0 && units[strings.ToLower(strings.TrimSuffix(rest[0], "."))] {
		rest = rest[1:]
	}

	var nums []float64
	for _, t := range rest {
		if isNumber(t) {
			nums = append(nums, toNumber(t))
		}
	}

	// строка с номером и числами, но без текста — потеряно наименование
	if !hasLetter(name) {
		if hasIndex && len(nums) >= 2 {
			return item, "в строке нет наименования товара", false
		}
		return item, "", false
	}
	if len(nums) == 0 {
		// просто текст без чисел (шапка, адрес) — пропускаем
		return item, "", false
	}

	item.Name = name

	count := nums[0]
	if count != math.Trunc(count) || count < 0 {
		return item, fmt.Sprintf("товар %q: количество %v не целое", name, count), false
	}
	item.Count = int(count)

	if len(nums) > 1 && nums[1] >= 0 {
		item.Price = strconv.FormatFloat(nums[1], 'f', 2, 64)
	}
	return item, "", true
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func normalizeNum(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", "")
	return strings.ReplaceAll(s, ",", ".")
}

func isNumber(s string) bool {
	_, err := strconv.ParseFloat(normalizeNum(s), 64)
	return err == nil
}

func toNumber(s string) float64 {
	f, _ := strconv.ParseFloat(normalizeNum(s), 64)
	return f
}
