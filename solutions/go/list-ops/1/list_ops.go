package listops

// IntList is an abstraction of a list of integers which we can define methods on
type IntList []int

func (s IntList) Foldl(fn func(int, int) int, initial int) int {
	acc := initial

	for _, item := range s {
		acc = fn(acc, item)
	}

	return acc
}

func (s IntList) Foldr(fn func(int, int) int, initial int) int {
	acc := initial

	for i := len(s) - 1; i >= 0; i-- {
		acc = fn(s[i], acc)
	}

	return acc
}

func (s IntList) Filter(fn func(int) bool) IntList {
	result := IntList{}

	for _, item := range s {
		if fn(item) {
			result = append(result, item)
		}
	}

	return result
}

func (s IntList) Length() int {
	return len(s)
}

func (s IntList) Map(fn func(int) int) IntList {
	result := make(IntList, 0, len(s))

	for _, item := range s {
		result = append(result, fn(item))
	}

	return result
}

func (s IntList) Reverse() IntList {
	result := make(IntList, len(s))

	for i := 0; i < len(s); i++ {
		result[i] = s[len(s)-1-i]
	}

	return result
}

func (s IntList) Append(lst IntList) IntList {
	result := make(IntList, 0, len(s)+len(lst))

	result = append(result, s...)
	result = append(result, lst...)

	return result
}

func (s IntList) Concat(lists []IntList) IntList {
	result := IntList{}

	for _, lst := range lists {
		result = append(result, lst...)
	}

	return result
}