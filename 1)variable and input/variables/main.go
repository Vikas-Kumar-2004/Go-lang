package main
import "fmt"

// jwtToken:=3000000000;// not allowed walrus operator in gloabal scope

//for public varibale put first letter as Capital
const LoginToken string="dkjfdkdjhfkdls"// allowed


func main(){
	fmt.Println("Variables in Go");
	 var name string ="Vikas"
	fmt.Println("Name: ",name);
	fmt.Printf("Variable is of type : %T \n",name)


	var isLoggedIn bool=true;
	fmt.Println("Is Logged In:",isLoggedIn)

	var smallVal uint8=255
	fmt.Println(smallVal)
	fmt.Printf("Variable is of type : %T \n",smallVal)

	var smallFloat float32=255.23432343467389
	fmt.Println(smallFloat)//return value upto 5 digit after decimal  for float32,check for 64 also
	fmt.Printf("Variable is of type: %T \n",smallFloat)
   
	fmt.Println("---------Default values and some aliases--------")
    
	var anotherVariable int
	fmt.Println(anotherVariable)// return 0
	fmt.Printf("Variable is of type: %T \n",anotherVariable)


	fmt.Println("---------Implicit Type --------")
    var website="www.deliverItByUrbanHarvest.in"
	fmt.Println(website)

	fmt.Println("---------No var style  --------")
    numberOfUser:=73747
	fmt.Println(numberOfUser)





 
}