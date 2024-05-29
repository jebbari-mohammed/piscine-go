package piscine
func Atoi(s string) int {
  y := []rune(s)
  result := 0
  d := 1

 if len(y) > 1 {
    for _, x:= range y {
  if y[0] == '-' && (y[1] >= '0' && y[1] <= '9') {
      d = -1 
    }
    if y[0]== '+' && (y[1] >= '0' && y[1] <= '9'){
      d = 1
  }
    if x >= '0' && x <= '9' {
result = result*10 + int(x- '0')
  }else {
      d = 0
  }
  
  }
}
   return result*d
}