package createnetwork

import (
	"os"
)

type Network struct {
	Name             string
	Organizations    []Organization
	OrdererHostPort  string
	OrdererAdminPort string
	OrdererOpsPort   string
}

type Organization struct {
	Name          string
	Domain        string
	Msp           string
	PeerPort      int
	ChaincodePort int
	OpsPort       int
	Users         int
}

func CreateArea(networkName string) (string, error) {
	err := os.Mkdir("../../"+networkName, 0777)
	if err != nil {
		return "", err
	}

	networkPath := "../../" + networkName

	err = os.Mkdir(networkPath+"/configtx", 0777)
	if err != nil {
		return "", err
	}

	err = os.MkdirAll(networkPath+"/organizations/cryptogen", 0777)
	if err != nil {
		return "", err
	}

	err = os.MkdirAll(networkPath+"/scripts/internal", 0777)
	if err != nil {
		return "", err
	}

	err = os.MkdirAll(networkPath+"/compose/docker/peercfg", 0777)
	if err != nil {
		return "", err
	}

	return networkPath, nil
}
