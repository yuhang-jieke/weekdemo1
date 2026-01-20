package init

import (
	"fmt"

	"github.com/spf13/viper"
	"github.com/yuhang-jieke/weekdemo1/ziyan/user-server/basic/config"
)

func ConfigInit() {
	viper.SetConfigFile("C:\\Users\\ZhuanZ\\Desktop\\weekdemo1\\ziyan\\user-server\\dev.yaml")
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
