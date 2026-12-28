package lib

type Done []<-chan int

func Kind(v any) string {
	switch v := v.(type) {
	case []chan int:
		return "both"
	case []<-chan int:
		return "receive"
	case []chan<- int:
		return "send"
	case Done:
		return "Done"
	case map[string]<-chan int:
		if v == nil {
			return "nil map"
		}
		return "map"
	}
	return "other"
}
