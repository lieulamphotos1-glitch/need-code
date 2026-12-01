package gostackqueuedeque

import (
	"fmt"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-stack-lifo",
		Name:            "IntStack hoạt động đúng thứ tự LIFO",
		Kind:            "sample",
		InputDisplay:    "Push(10), Push(20), Push(30), Peek, Pop, Pop, Peek, Pop, Pop",
		ExpectedDisplay: "Peek=30, Pop=30,20, Peek=10, Pop=10, rỗng=(0,false)",
	}, func() (string, error) {
		var s IntStack
		s.Push(10)
		s.Push(20)
		s.Push(30)
		if s.Len() != 3 {
			return testkit.MustJSON(s.Len()), fmt.Errorf("Len sai: nhận %d, kỳ vọng 3", s.Len())
		}
		if v, ok := s.Peek(); !ok || v != 30 {
			return testkit.MustJSON(v), fmt.Errorf("Peek sai: nhận (%d, %v), kỳ vọng (30, true)", v, ok)
		}
		var popped []int
		for i := 0; i < 2; i++ {
			v, ok := s.Pop()
			if !ok {
				return testkit.MustJSON(popped), fmt.Errorf("Pop lần %d thất bại ngoài ý muốn", i+1)
			}
			popped = append(popped, v)
		}
		if !slices.Equal(popped, []int{30, 20}) || s.Len() != 1 {
			return testkit.MustJSON(popped), fmt.Errorf("hai lần Pop đầu sai: %v, Len=%d", popped, s.Len())
		}
		if v, ok := s.Peek(); !ok || v != 10 {
			return testkit.MustJSON(v), fmt.Errorf("Peek phần tử cuối sai: nhận (%d, %v)", v, ok)
		}
		if v, ok := s.Pop(); !ok || v != 10 {
			return testkit.MustJSON(v), fmt.Errorf("Pop phần tử cuối sai: nhận (%d, %v)", v, ok)
		}
		if v, ok := s.Pop(); ok || v != 0 {
			return testkit.MustJSON(v), fmt.Errorf("Pop khi rỗng phải trả về (0, false), nhận (%d, %v)", v, ok)
		}
		return testkit.MustJSON(popped), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-deque-two-ends",
		Name:            "IntDeque thêm và rút ở cả hai đầu",
		Kind:            "sample",
		InputDisplay:    "PushBack(2), PushFront(1), PushBack(3), PushFront(0) -> rút xen kẽ 2 đầu",
		ExpectedDisplay: "PopFront=0, PopBack=3, PopFront=1, PopBack=2",
	}, func() (string, error) {
		var d IntDeque
		d.PushBack(2)
		d.PushFront(1)
		d.PushBack(3)
		d.PushFront(0)
		if d.Len() != 4 {
			return testkit.MustJSON(d.Len()), fmt.Errorf("Len sai: nhận %d, kỳ vọng 4", d.Len())
		}
		v1, ok1 := d.PopFront()
		v2, ok2 := d.PopBack()
		v3, ok3 := d.PopFront()
		v4, ok4 := d.PopBack()
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return "", fmt.Errorf("rút phần tử hợp lệ nhưng nhận ok=false")
		}
		got := []int{v1, v2, v3, v4}
		want := []int{0, 3, 1, 2}
		if !slices.Equal(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("thứ tự rút sai: nhận %v, kỳ vọng %v", got, want)
		}
		if d.Len() != 0 {
			return testkit.MustJSON(d.Len()), fmt.Errorf("Len sau khi rút hết phải là 0, nhận %d", d.Len())
		}
		return testkit.MustJSON(got), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-deque-wrap-and-grow",
		Name:            "IntDeque xoay vòng và mở rộng nhiều lần khớp mô hình tham chiếu",
		Kind:            "hidden",
		InputDisplay:    "chuỗi 600 thao tác xen kẽ PushFront, PushBack, PopFront, PopBack vượt nhiều ngưỡng mở rộng",
		ExpectedDisplay: "khớp 100% với hàng đợi tham chiếu ở mọi bước",
	}, func() (string, error) {
		var d IntDeque
		var ref []int

		// Giai đoạn 1: Đẩy và rút xen kẽ để tạo lệch chỉ số head trước khi mở rộng.
		for i := 0; i < 6; i++ {
			d.PushBack(i)
			ref = append(ref, i)
		}
		for i := 0; i < 4; i++ {
			got, ok := d.PopFront()
			if !ok || got != ref[0] {
				return testkit.MustJSON(got), fmt.Errorf("giai đoạn 1 PopFront sai tại bước %d: nhận (%d,%v), kỳ vọng %d", i, got, ok, ref[0])
			}
			ref = ref[1:]
		}

		// Giai đoạn 2: Trộn lẫn 4 thao tác trên 600 bước, ép ring buffer mở rộng nhiều lần khi head != 0.
		for step := 1; step <= 600; step++ {
			switch step % 5 {
			case 0, 1:
				val := step * 3
				d.PushBack(val)
				ref = append(ref, val)
			case 2:
				val := -step
				d.PushFront(val)
				ref = append([]int{val}, ref...)
			case 3:
				got, ok := d.PopFront()
				if len(ref) == 0 {
					if ok {
						return "", fmt.Errorf("bước %d: PopFront rỗng nhưng trả về ok=true", step)
					}
				} else {
					want := ref[0]
					ref = ref[1:]
					if !ok || got != want {
						return testkit.MustJSON(got), fmt.Errorf("bước %d: PopFront sai, nhận (%d,%v), kỳ vọng %d", step, got, ok, want)
					}
				}
			case 4:
				got, ok := d.PopBack()
				if len(ref) == 0 {
					if ok {
						return "", fmt.Errorf("bước %d: PopBack rỗng nhưng trả về ok=true", step)
					}
				} else {
					want := ref[len(ref)-1]
					ref = ref[:len(ref)-1]
					if !ok || got != want {
						return testkit.MustJSON(got), fmt.Errorf("bước %d: PopBack sai, nhận (%d,%v), kỳ vọng %d", step, got, ok, want)
					}
				}
			}
			if d.Len() != len(ref) {
				return testkit.MustJSON(d.Len()), fmt.Errorf("bước %d: Len lệch, nhận %d, kỳ vọng %d", step, d.Len(), len(ref))
			}
		}

		// Rút sạch phần còn lại và kiểm tra toàn bộ thứ tự.
		for len(ref) > 0 {
			got, ok := d.PopFront()
			want := ref[0]
			ref = ref[1:]
			if !ok || got != want {
				return testkit.MustJSON(got), fmt.Errorf("rút cuối sai: nhận (%d,%v), kỳ vọng %d", got, ok, want)
			}
		}
		return "ok", nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-fifo-queue-pattern",
		Name:            "IntDeque hoạt động như hàng đợi FIFO 10000 phần tử",
		Kind:            "hidden",
		InputDisplay:    "cửa sổ FIFO kích thước tối đa 32 chạy qua 10000 phần tử",
		ExpectedDisplay: "mọi phần tử ra đúng thứ tự vào",
	}, func() (string, error) {
		var q IntDeque
		const total = 10000
		nextOut := 0
		for i := 0; i < total; i++ {
			q.PushBack(i)
			if q.Len() > 32 {
				v, ok := q.PopFront()
				if !ok || v != nextOut {
					return testkit.MustJSON(v), fmt.Errorf("FIFO sai tại %d: nhận (%d,%v)", nextOut, v, ok)
				}
				nextOut++
			}
		}
		for q.Len() > 0 {
			v, ok := q.PopFront()
			if !ok || v != nextOut {
				return testkit.MustJSON(v), fmt.Errorf("rút FIFO cuối sai tại %d: nhận (%d,%v)", nextOut, v, ok)
			}
			nextOut++
		}
		if nextOut != total {
			return testkit.MustJSON(nextOut), fmt.Errorf("số lượng phần tử rút thiếu: %d/%d", nextOut, total)
		}
		return fmt.Sprintf("processed=%d", nextOut), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "edge-empty-zero-and-reuse",
		Name:            "Biên zero-value, phần tử mang giá trị 0 và tái sử dụng sau khi cạn",
		Kind:            "edge",
		InputDisplay:    "rút khi rỗng, nạp giá trị 0, rút cạn rồi nạp lại",
		ExpectedDisplay: "phân biệt chính xác (0, true) với (0, false)",
	}, func() (string, error) {
		var s IntStack
		if _, ok := s.Peek(); ok {
			return "", fmt.Errorf("Peek trên IntStack rỗng phải trả về ok=false")
		}
		if _, ok := s.Pop(); ok {
			return "", fmt.Errorf("Pop trên IntStack rỗng phải trả về ok=false")
		}
		s.Push(0)
		if v, ok := s.Peek(); !ok || v != 0 {
			return "", fmt.Errorf("Peek giá trị 0 hợp lệ phải trả về (0, true), nhận (%d, %v)", v, ok)
		}
		if v, ok := s.Pop(); !ok || v != 0 {
			return "", fmt.Errorf("Pop giá trị 0 hợp lệ phải trả về (0, true), nhận (%d, %v)", v, ok)
		}
		s.Push(-42)
		if v, ok := s.Pop(); !ok || v != -42 {
			return "", fmt.Errorf("tái sử dụng IntStack sau khi cạn bị lỗi: nhận (%d, %v)", v, ok)
		}

		var d IntDeque
		if _, ok := d.PopFront(); ok {
			return "", fmt.Errorf("PopFront trên IntDeque rỗng phải trả về ok=false")
		}
		if _, ok := d.PopBack(); ok {
			return "", fmt.Errorf("PopBack trên IntDeque rỗng phải trả về ok=false")
		}
		d.PushFront(0)
		if v, ok := d.PopBack(); !ok || v != 0 {
			return "", fmt.Errorf("PopBack giá trị 0 hợp lệ phải trả về (0, true), nhận (%d, %v)", v, ok)
		}
		d.PushBack(99)
		if v, ok := d.PopFront(); !ok || v != 99 || d.Len() != 0 {
			return "", fmt.Errorf("tái sử dụng IntDeque sau khi cạn bị lỗi: nhận (%d, %v), Len=%d", v, ok, d.Len())
		}
		return "ok", nil
	})

	runPerf(t)
}
