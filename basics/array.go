package main
import "fmt"

func main(){
  var arr1 = [5]int16{2,4,6,8,10} //deklarasi array dengan menentukan panjang nilai
  arr2 := [...]float64{0.5, 3.14, 2.5} //deklarasi dengan := tanpa panjang nilai
  
  fmt.Println(arr1)//menampilkan semua elemen dalam bentuk array
  fmt.Println(arr2[1]) //menampilkan elemen array berdasarkan indeks
  
  arr2[2] = 1.5 //mengubah nilai elemen array
  fmt.Println(arr2[2])
}