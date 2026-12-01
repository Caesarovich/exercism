package listops

// IntList is an abstraction of a list of integers which we can define methods on
type IntList []int

func (s IntList) Foldl(fn func(int, int) int, initial int) int {
	result := initial
	
	for _, v := range s {
		result = fn(result, v)
	}
	
	return result
} 

func (s IntList) Foldr(fn func(int, int) int, initial int) int {
	result := initial
	
	for i := s.Length() - 1; i >= 0; i -= 1  {
		result = fn(s[i], result)
	}
	
	return result
}

func (s IntList) Filter(fn func(int) bool) IntList {
	result := IntList{}
	
	for _, v := range s {
		if fn(v) {
			result = append(result, v)
		}
	}
	
	return result
}

func (s IntList) Length() int {
	length := 0
	
	for range s {
		length += 1
	}
	
	return length
}

func (s IntList) Map(fn func(int) int) IntList {
	result := make(IntList, s.Length())
	
	for i, v := range s {
		result[i] = fn(v)
	}
	
	return result
}

func (s IntList) Reverse() IntList {
	length := s.Length()
	result := make(IntList, length)
	
	for i, v := range s {
		result[length - i - 1] = v
	}
	
	return result
}

func (s IntList) Append(lst IntList) IntList {
	a_length, b_length := s.Length(), lst.Length()
	
	result := make(IntList, a_length + b_length)
	
	copy(result, s)
	copy(result[a_length:], lst)
	
	return result
}

func (s IntList) Concat(lists []IntList) IntList {
	for _, v := range lists {
		s = s.Append(v)
	}
	
	return s
}
