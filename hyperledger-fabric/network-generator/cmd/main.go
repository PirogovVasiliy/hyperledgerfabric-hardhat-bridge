package main

import (
	"fmt"
	"generator/internal/createconfigs"
	"generator/internal/createnetwork"
	"log"
)

//const netPath = "../../test-generator"

func main() {
	networkname := "test-generator"
	networkPath, err := createnetwork.CreateArea(networkname)
	if err != nil {
		log.Panic(err)
	}
	fmt.Println(networkPath)

	org1 := createnetwork.Organization{
		Name:          "Org1",
		Domain:        "org1.example.com",
		Msp:           "Org1MSP",
		PeerPort:      7051,
		ChaincodePort: 7052,
		OpsPort:       9444,
		Users:         3,
	}
	org2 := createnetwork.Organization{
		Name:          "Org2",
		Domain:        "org2.example.com",
		Msp:           "Org2MSP",
		PeerPort:      9051,
		ChaincodePort: 9052,
		OpsPort:       9445,
		Users:         2,
	}

	organizations := make([]createnetwork.Organization, 0)
	organizations = append(organizations, org1)
	organizations = append(organizations, org2)

	network := createnetwork.Network{
		Name:             "fabric_base",
		Organizations:    organizations,
		OrdererHostPort:  "7050",
		OrdererAdminPort: "7053",
		OrdererOpsPort:   "9443",
	}

	err = createconfigs.CreateConfigs(network, networkPath)
	fmt.Println(err)
}
