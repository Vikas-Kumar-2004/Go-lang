package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"coursename"` //it is like alias `json:"coursename"` instead of Name ,we get coursename in JSIN Data
	Price    int
	Platform string `json:"website"`
	Password string `json:"-"` // this json hides Password field in json data
	Tags     []string
}

func DecodeJson() {
	jsonDataFromWeb := []byte(`
	
	  {
                "coursename": "Python",
                "Price": 199,
                "website": "LearnCodeOnline.in",
                "Tags": ["data","ml"]
        }
	`)

	var locCourse course

	checkValid := json.Valid(jsonDataFromWeb)

	if checkValid {
		fmt.Println("Json was Valid")

		json.Unmarshal(jsonDataFromWeb, &locCourse)

		fmt.Printf("%#v\n", locCourse)
		// fmt.Print("courses:",locCourse)


	}else{
		fmt.Println("Json was not valid")
	}

	// some cases where you just want to add data to key value

	// interface we used because value of key can be array,int ,string ,anything
	var myOnlineData map [string]interface{}
	json.Unmarshal(jsonDataFromWeb,&myOnlineData)

		fmt.Printf("%#v\n", myOnlineData)

		for k,v:=range myOnlineData{
			fmt.Printf("key :%v and value :%v and type is: %T\n",k,v,v)
		}




}

func EncodeJson() {
	lcoCourses := []course{
		{"ReactJS", 299, "LearnCodeOnline.in", "abc123", []string{"web-dev", "js"}},
		{"NodeJS", 399, "LearnCodeOnline.in", "abc124", []string{"backend", "js"}},
		{"Golang", 499, "LearnCodeOnline.in", "abc125", nil},
		{"Python", 199, "LearnCodeOnline.in", "abc126", []string{"data", "ml"}},
	}

	// package this data as json data

	//finalJSON
	// finalJson, err := json.Marshal(lcoCourses) // unanble to read it  ,so meshup
	finalJson, err := json.MarshalIndent(lcoCourses, "", "\t")

	if err != nil {
		panic(err)
	}

	fmt.Printf("%s", finalJson)

}

func main() {

	fmt.Println("------------Bit more about json-------------")
	// EncodeJson()

	DecodeJson()
}
