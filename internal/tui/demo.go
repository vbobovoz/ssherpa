package tui

import "github.com/vbobovoz/ssherpa/internal/host"

func demoHosts() []host.Host {
	return []host.Host{
		{
			Name:        "web-prod-01",
			Address:     "10.0.1.10",
			User:        "ubuntu",
			Port:        22,
			Group:       "production",
			Description: "some long description for production web 01 server",
		},
		{
			Name:        "web-prod-02",
			Address:     "10.0.1.11",
			User:        "ubuntu",
			Port:        22,
			Group:       "production",
			Description: "description for production",
		},
		{
			Name:        "db-prod-01",
			Address:     "10.0.2.10",
			User:        "postgres",
			Port:        2222,
			Group:       "production",
			Description: "",
		},
		{
			Name:        "redis-dev",
			Address:     "10.0.3.15",
			User:        "root",
			Port:        22,
			Group:       "",
			Description: "redis from development",
		},
		{
			Name:        "monitoring",
			Address:     "10.0.4.20",
			User:        "admin",
			Port:        22,
			Group:       "infra",
			Description: "Описание на русском языке",
		},
		{
			Name:        "bastion so long name deploy infra 2200 idk what write here",
			Address:     "bastion.example.com",
			User:        "deploy",
			Port:        2200,
			Group:       "infra",
			Description: "important bastion",
		},
	}
}
