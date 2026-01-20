package init

import (
	"fmt"
	"sync"

	"github.com/yuhang-jieke/weekdemo1/ziyan/user-server/basic/config"
	"github.com/yuhang-jieke/weekdemo1/ziyan/user-server/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func MysqlInit() {
	conf := config.GlobalConf.Mysql
	var err error
	once := sync.Once{}
	// 参考 https://github.com/go-sql-driver/mysql#dsn-data-source-name 获取详情
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		conf.User,
		conf.Password,
		conf.Host,
		conf.Port,
		conf.Database,
	)
	once.Do(func() {
		config.DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			panic("数据库连接失败")
		}
		fmt.Println("数据库连接成功")
	})
	err = config.DB.AutoMigrate(&model.Friend{})
	if err != nil {
		panic("数据表迁移失败")
	}
	fmt.Println("数据表迁移成功")
}
