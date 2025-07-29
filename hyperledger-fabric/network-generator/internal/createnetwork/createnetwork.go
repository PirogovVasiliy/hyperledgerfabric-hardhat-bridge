package createnetwork

import (
	"fmt"
	"io"
	"os"
)

const templatesPath = "../templates/"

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

	err = CopyFile(templatesPath+"core.yaml", networkPath+"/compose/docker/peercfg/core.yaml")
	if err != nil {
		return "", err
	}

	return networkPath, nil
}

func CopyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("не удалось открыть файл %s: %w", src, err)
	}
	defer sourceFile.Close()

	destinationFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("не удалось создать файл %s: %w", dst, err)
	}
	defer destinationFile.Close()

	_, err = io.Copy(destinationFile, sourceFile)
	if err != nil {
		return fmt.Errorf("ошибка копирования из %s в %s: %w", src, dst, err)
	}

	return nil
}
