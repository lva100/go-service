package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"

	"github.com/lva100/go-service/config"
	"github.com/xuri/excelize/v2"
)

type SoapResponse struct {
	XMLName xml.Name
	Body    SoapBody
}

type SoapSSResponse struct {
	XMLName xml.Name
	Body    SoapSSBody
}

type SoapSSBody struct {
	XMLName                           xml.Name
	FindPersonsByPersCriteriaResponse SoapPersonSSDataResponse `xml:"findPersonsByPersCriteriaResponse"`
}

type SoapBody struct {
	XMLName               xml.Name
	GetPersonDataResponse SoapPersonDataResponse `xml:"getPersonDataResponse"`
}

type SoapPersonSSDataResponse struct {
	XMLName           xml.Name `xml:"findPersonsByPersCriteriaResponse"`
	ExternalRequestId string   `xml:"externalRequestId"`
	Persons           Persons  `xml:"persons"`
}

type SoapPersonDataResponse struct {
	XMLName           xml.Name `xml:"getPersonDataResponse"`
	ExternalRequestId string   `xml:"externalRequestId"`
	Pd                SoapPD   `xml:"pd"`
}

type Persons struct {
	XMLName             xml.Name        `xml:"persons"`
	PersonDataShortItem PersonDataShort `xml:"personDataShortItem"`
	Oip                 string          `xml:"oip"`
}

type PersonDataShort struct {
	XMLName xml.Name `xml:"personDataShortItem"`
	Oip     string   `xml:"oip"`
}

type SoapPD struct {
	XMLName xml.Name   `xml:"pd"`
	Policy  SoapPolicy `xml:"policy"`
}

type SoapPolicy struct {
	XMLName     xml.Name   `xml:"policy"`
	PolicyItems SoapPolItm `xml:"policyItems"`
}

type SoapPolItm struct {
	XMLName    xml.Name `xml:"policyItems"`
	Enp        string   `xml:"enp"`
	Surname    string   `xml:"surname"`
	Patronymic string   `xml:"patronymic"`
	FirstName  string   `xml:"firstName"`
}

func main() {
	var result SoapSSResponse
	var resultItog SoapResponse
	var ss string
	var dr string

	config.Init(".env")

	f, err := excelize.OpenFile("list.xlsx")
	if err != nil {
		log.Fatalln(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	for i := 2; i <= 290; i++ {
		ss, err = f.GetCellValue("Sheet1", fmt.Sprintf("B%d", i))
		if err != nil {
			log.Fatalln(err)
		}
		dr, err = f.GetCellValue("Sheet1", fmt.Sprintf("A%d", i))
		if err != nil {
			log.Fatalln(err)
		}

		fmt.Printf("Обрабатывается персона со СНИЛС: %s и ДР: %s \n", ss, dr)

		url := "http://10.255.87.30/api/t-foms/integration/ws/24.1.2/wsdl/mpiPersonInfoServiceWs"
		client := &http.Client{}
		// sRequestContent := generateRequestContent(config.GetTestEnp())
		sRequestContent := generateRequestSSContent(ss, dr)
		requestContent := []byte(sRequestContent)
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestContent))
		if err != nil {
			log.Fatalln(err)
		}

		req.Header.Add("Content-Type", "text/xml; charset=utf-8")
		req.Header.Add("Accept", "text/xml")
		req.Header.Add("X-Auth-Token", config.GetToken())
		resp, err := client.Do(req)
		if err != nil {
			log.Fatalln(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			log.Fatalln("Error Respose " + resp.Status)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatalln(err)
		}
		// fmt.Println(string(body))

		err = xml.Unmarshal(body, &result)
		if err != nil {
			log.Fatalln(err)
		}

		// fmt.Println(result)
		// fmt.Println("ID запроса:", result.Body.FindPersonsByPersCriteriaResponse.ExternalRequestId)
		// fmt.Println("OIP персоны:", result.Body.FindPersonsByPersCriteriaResponse.Persons.PersonDataShortItem.Oip)

		sRequestContent = generateRequestOIPContent(result.Body.FindPersonsByPersCriteriaResponse.Persons.PersonDataShortItem.Oip)
		requestContent = []byte(sRequestContent)
		req, err = http.NewRequest("POST", url, bytes.NewBuffer(requestContent))
		if err != nil {
			log.Fatalln(err)
		}

		req.Header.Add("Content-Type", "text/xml; charset=utf-8")
		req.Header.Add("Accept", "text/xml")
		req.Header.Add("X-Auth-Token", config.GetToken())
		resp, err = client.Do(req)
		if err != nil {
			log.Fatalln(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			log.Fatalln("Error Respose " + resp.Status)
		}
		body, err = io.ReadAll(resp.Body)
		if err != nil {
			log.Fatalln(err)
		}
		err = xml.Unmarshal(body, &resultItog)
		if err != nil {
			log.Fatalln(err)
		}

		if err := f.SetCellValue("Sheet1", fmt.Sprintf("C%d", i), resultItog.Body.GetPersonDataResponse.Pd.Policy.PolicyItems.Enp); err != nil {
			log.Fatalln(err)
		}
		if err := f.SetCellValue("Sheet1", fmt.Sprintf("D%d", i), resultItog.Body.GetPersonDataResponse.Pd.Policy.PolicyItems.Surname); err != nil {
			log.Fatalln(err)
		}
		if err := f.SetCellValue("Sheet1", fmt.Sprintf("E%d", i), resultItog.Body.GetPersonDataResponse.Pd.Policy.PolicyItems.FirstName); err != nil {
			log.Fatalln(err)
		}
		if err := f.SetCellValue("Sheet1", fmt.Sprintf("F%d", i), resultItog.Body.GetPersonDataResponse.Pd.Policy.PolicyItems.Patronymic); err != nil {
			log.Fatalln(err)
		}
		/*
			fmt.Println("ID запроса:", resultItog.Body.GetPersonDataResponse.ExternalRequestId)
			fmt.Println("ENP:", resultItog.Body.GetPersonDataResponse.Pd.Policy.PolicyItems.Enp)
			fmt.Println("Фамилия:", resultItog.Body.GetPersonDataResponse.Pd.Policy.PolicyItems.Surname)
			fmt.Println("Имя:", resultItog.Body.GetPersonDataResponse.Pd.Policy.PolicyItems.FirstName)
			fmt.Println("Отчество:", resultItog.Body.GetPersonDataResponse.Pd.Policy.PolicyItems.Patronymic)*/
	}
	if err := f.Save(); err != nil {
		log.Fatalln(err)
	}

}

func generateRequestContent(enp string) string {
	type QueryData struct {
		Enp string
	}

	const templ = `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:mpip="http://ffoms.ru/types/24.1.2/mpiPersonInfoSchema" xmlns:com="http://ffoms.ru/types/24.1.2/commonTypes">
		   <soapenv:Header/>
		   <soapenv:Body>
		      <mpip:getPersonDataRequest>
		         <com:externalRequestId>ECE1D14C-AEA8-4D2A-87F6-BE7A5EBCAA66</com:externalRequestId>
		         <mpip:personDataSearchParams>
		            <mpip:personSearchInfo>
		               <mpip:pcy>
		                  <com:enp>{{.Enp}}</com:enp>
		               </mpip:pcy>
		            </mpip:personSearchInfo>
		         </mpip:personDataSearchParams>
		      </mpip:getPersonDataRequest>
		   </soapenv:Body>
		</soapenv:Envelope>`

	querydata := QueryData{Enp: enp}
	tmpl, err := template.New("getFerzlPersonData").Parse(templ)
	if err != nil {
		panic(err)
	}
	var doc bytes.Buffer
	err = tmpl.Execute(&doc, querydata)
	if err != nil {
		panic(err)
	}
	return doc.String()
}

func generateRequestSSContent(ss, dr string) string {
	type QueryData struct {
		Ss string
		Dr string
	}
	const templSS = `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:mpip="http://ffoms.ru/types/24.1.2/mpiPersonInfoSchema" xmlns:com="http://ffoms.ru/types/24.1.2/commonTypes">
   <soapenv:Header/>
   <soapenv:Body>
      <mpip:findPersonsByPersCriteriaRequest>
         <com:externalRequestId>B16DFB17-865A-4B73-9ADC-B04432F43298</com:externalRequestId>
         <mpip:persCriteria>
           <mpip:personSearchInfo>
              <mpip:snilsDr>
                  <mpip:snils>{{.Ss}}</mpip:snils>
                  <mpip:birthDay>{{.Dr}}</mpip:birthDay>
               </mpip:snilsDr>
            </mpip:personSearchInfo>
         </mpip:persCriteria>
      </mpip:findPersonsByPersCriteriaRequest>
   </soapenv:Body>
</soapenv:Envelope>`

	querydata := QueryData{Ss: ss, Dr: dr}
	tmpl, err := template.New("getFerzlPersonSSData").Parse(templSS)
	if err != nil {
		panic(err)
	}
	var doc bytes.Buffer
	err = tmpl.Execute(&doc, querydata)
	if err != nil {
		panic(err)
	}
	return doc.String()
}

func generateRequestOIPContent(oip string) string {
	type QueryData struct {
		Oip string
	}

	const templOIP = `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:mpip="http://ffoms.ru/types/24.1.2/mpiPersonInfoSchema" xmlns:com="http://ffoms.ru/types/24.1.2/commonTypes">
   <soapenv:Header/>
   <soapenv:Body>
      <mpip:getPersonDataHistoryRequest>
         <com:externalRequestId>B16DFB17-865A-4B73-9ADC-B04432F43298</com:externalRequestId>
         <mpip:personDataHistorySearchParams>
            <mpip:personSearchInfo>
               <mpip:oip>{{.Oip}}</mpip:oip>
           </mpip:personSearchInfo>
          <mpip:show>OmsPolicy Dudl Snils</mpip:show>   
        </mpip:personDataHistorySearchParams>
      </mpip:getPersonDataHistoryRequest>
   </soapenv:Body>
</soapenv:Envelope>`

	querydata := QueryData{Oip: oip}
	tmpl, err := template.New("getFerzlOIPPersonData").Parse(templOIP)
	if err != nil {
		panic(err)
	}
	var doc bytes.Buffer
	err = tmpl.Execute(&doc, querydata)
	if err != nil {
		panic(err)
	}
	return doc.String()
}
