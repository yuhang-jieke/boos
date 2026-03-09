package inits

import (
	"fmt"

	"github.com/spf13/viper"
	"github.com/yuhang-jieke/boos/srv/user-server/basic/config"
)

func ConfigInit() {
	viper.SetConfigFile("C:\\Users\\ZhuanZ\\Desktop\\week2\\boos\\config.yaml")
	err := viper.ReadInConfig()
	if err != nil {
		return
	}
	err = viper.Unmarshal(&config.GlobalConf)
	if err != nil {
		return
	}
	fmt.Println("配置文件读取成功")
}
