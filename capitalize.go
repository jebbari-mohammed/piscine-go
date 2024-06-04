package piscine 
func Capitalize(s string) string {
  y:= []rune(s)
  for i:=0 ; i<= len(y)-1 ; i++ {
    if y[i] >= 'A' && y[i]<= 'Z' {
      y[i] = y[i] + ('a'-'A')
    }
    if y[0] >= 'a' && y[0]<= 'z' {
      y[0] = y[0] - ('a'-'A')
    } 
  }
  for i := 0 ; i< len(y) - 1 ; i++ {
    if y[i] >= 'a' && y[i]<= 'z' || y[i] >= 'A' && y[i]<= 'Z' || y[i] >= '0' && y[i]<= '9' {
      continue
    } else {
      if y[i+1] >= 'a' && y[i+1]<= 'z' {
      y[i+1] = y[i+1] - 32
      }
    }
    
  }
  return string(y)
  }
