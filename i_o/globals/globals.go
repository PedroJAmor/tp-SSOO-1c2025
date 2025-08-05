package globals

type ConfigIO struct {
	Ip_kernel   string `json:"ip_kernel"`
	Port_kernel int    `json:"port_kernel"`
	Ip_io		string `json:"ip_io"`
	Port_io     int `json:"port_io"`
	Log_level   string `json:"log_level"`
	Mensaje     string `json:"mensaje"`
}


var ClientConfig *ConfigIO

var NombreIO string
var IdIO int

type PaqueteIO struct {
	PID      int `json:"pid"`
    TiempoIO int    `json:"tiempo_io"`

}
