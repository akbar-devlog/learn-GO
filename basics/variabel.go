package main
import "fmt"

func main(){
  var name string //deklarasi variabel tanpa nilai/value harus di ikuti dengan tipe data
  var age int = 20 //deklarasi variabel dengan value
  address := "Medan" //short variabel tipe data diset berdasarkan value
  name = "Udin"
  const id = 121; //variabel konstanta
  //menampilkan variabel
  fmt.Println(name)
  fmt.Printf("Nilai: %v dan tipe: %T \n",address, address) //formatting output %v=mengambil value variabel, %T mengambil tipe data variabel
  fmt.Println(age)
}