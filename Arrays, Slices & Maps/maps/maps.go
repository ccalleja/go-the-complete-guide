package maps

import "fmt"

func main() {
	// maps - key, value
	websites := map[string]string{
		"AWS":    "https://aws.amazon.com/",
		"Google": "https://www.google.com/",
	}

	fmt.Println(websites)
	fmt.Println(websites["AWS"])
	// case sensitive - no errors if keys not found
	fmt.Println(websites["aws"])

	websites["LinkedIn"] = "https://www.linkedin.com/"
	fmt.Println(websites)

	delete(websites, "AWS")
	fmt.Println(websites)
}
