package modbus

type Config struct {
	Connection struct {
		Mode string `yaml:"mode"`
		RTU  struct {
			Port     string `yaml:"port"`
			Baudrate int    `yaml:"baudrate"`
			DataBits int    `yaml:"databits"`
			Parity   string `yaml:"parity"`
			StopBits int    `yaml:"stopbits"`
		} `yaml:"rtu"`
		TCP struct {
			Address string `yaml:"address"`
		} `yaml:"tcp"`
	} `yaml:"connection"`
	Tasks []TaskConfig `yaml:"tasks"`
}

type TaskConfig struct {
	Name        string `yaml:"name"`
	SlaveID     byte   `yaml:"slave_id"`
	Function    byte   `yaml:"function"`
	Address     uint16 `yaml:"address"`
	Quantity    uint16 `yaml:"quantity"`
	ScanRate    int    `yaml:"scan_rate"`
	BaseAddress int    `yaml:"base_address"`
	Mode        string `yaml:"mode"`
	Type        string `yaml:"type"`
}

type RegisterResult struct {
	Register uint16      `json:"register"`
	Value    interface{} `json:"value"`
	Type     string      `json:"type"`
}
