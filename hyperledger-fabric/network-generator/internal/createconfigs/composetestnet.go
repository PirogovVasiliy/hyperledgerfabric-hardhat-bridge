package createconfigs

import (
	"fmt"
	"generator/internal/createnetwork"
	"io"
	"os"
	"strings"
	"text/template"
)

const templatesPath = "../templates/configs/"

func CreateConfigs(network createnetwork.Network, path string) error {
	err := copyFile(templatesPath+"core.yaml", path+"/compose/docker/peercfg/core.yaml")
	if err != nil {
		return err
	}

	err = copyFile(templatesPath+"crypto-config-orderer.yaml", path+"/organizations/cryptogen/crypto-config-orderer.yaml")
	if err != nil {
		return err
	}

	err = createComposeFile(network, path+"/compose/")
	if err != nil {
		return err
	}
	err = createDockerFile(network, path+"/compose/docker/")
	if err != nil {
		return err
	}

	err = createConfigtxFile(network, path+"/configtx/")
	if err != nil {
		return err
	}

	err = createCryptoConfigs(network, path+"/organizations/cryptogen/")

	return err
}

func createComposeFile(network createnetwork.Network, path string) error {
	tpl, err := template.ParseFiles(templatesPath + "compose-test-net.tmpl")
	if err != nil {
		return err
	}

	file, err := os.Create(path + "compose-test-net.yaml")
	if err != nil {
		return err
	}
	defer file.Close()

	err = tpl.Execute(file, network)
	if err != nil {
		return err
	}

	return nil
}

func createDockerFile(network createnetwork.Network, path string) error {
	tpl, err := template.ParseFiles(templatesPath + "docker-compose-test-net.tmpl")
	if err != nil {
		return err
	}

	file, err := os.Create(path + "docker-compose-test-net.yaml")
	if err != nil {
		return err
	}
	defer file.Close()

	err = tpl.Execute(file, network)
	if err != nil {
		return err
	}

	return nil
}

func createConfigtxFile(network createnetwork.Network, path string) error {
	tpl, err := template.ParseFiles(templatesPath + "configtx.tmpl")
	if err != nil {
		return err
	}

	file, err := os.Create(path + "configtx.yaml")
	if err != nil {
		return err
	}
	defer file.Close()

	err = tpl.Execute(file, network)
	if err != nil {
		return err
	}

	return nil
}

func createCryptoConfigs(network createnetwork.Network, path string) error {
	tpl, err := template.ParseFiles(templatesPath + "crypto-config.tmpl")
	if err != nil {
		return err
	}

	for _, organization := range network.Organizations {
		filename := "crypto-config-" + strings.ToLower(organization.Name) + ".yaml"
		file, err := os.Create(path + filename)
		if err != nil {
			return err
		}

		err = tpl.Execute(file, organization)
		if err != nil {
			return err
		}

		file.Close()
	}
	return nil
}

func copyFile(src, dst string) error {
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
