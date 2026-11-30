package main
import "fmt"

func main(){
	var cuaca string
	var ph int

	fmt.Print("Masukkan kondisi cuaca: ")
	fmt.Scan(&cuaca)
	fmt.Print("Masukkan peluang hujan (1-100): ")
	fmt.Scan(&ph)

	switch {
	case cuaca == "cerah" && ph < 20:
		fmt.Print("Cuaca cerah, tidak perlu membawa payung.")
	case (cuaca == "berawan" || cuaca == "mendung") && ph >= 50:
		fmt.Print("Langit mendung/berawan dan peluang hujan tinggi, bawa payung.")
	case (cuaca == "berawan" || cuaca == "mendung") && ph < 50:
		fmt.Print("Langit berawan/mendung, kemungkinan kecil hujan.")
	case cuaca == "hujan" && ph >= 70:
		fmt.Print("Hujan deras terprediksi, gunakan jas hujan atau payung kokoh.")
	case cuaca == "hujan" && ph < 70:
		fmt.Print("Prakiraan hujan ringan, siapkan payung.")
	default:
		fmt.Print("Kondisi atau kombinasi cuaca di luar aturan.")
	}
}