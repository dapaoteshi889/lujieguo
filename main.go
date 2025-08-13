package main

import (
	"bytes"
	"fmt"
	"github.com/gofrs/uuid"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"st/jsonUtils"
	"st/xconv"
	"time"
)

type ControlSpinRecords struct {
	ID               string  `json:"id"`
	GameID           string  `json:""`
	DataJSON         string  `json:""`
	GameMod          string  `json:""`
	RewardMulti      float64 `json:""`
	TotalRewardMulti float64
	GameStatus       int64 `json:""`
	NextStatus       int64 `json:""`
	TransactionID    int64 `json:""`
	RoundID          int64 `json:""`
	CreatedAt        int64 `json:""`
}

type SpinRequest struct {
	CS  string `json:"cs"`  // 控制参数
	ML  string `json:"ml"`  // 最大线路
	PF  string `json:"pf"`  // 平台标识
	ID  string `json:"id"`  // 游戏ID
	WK  string `json:"wk"`  // 工作密钥
	BTT string `json:"btt"` // 下注类型
	ATK string `json:"atk"` // 认证令牌
}

func main() {
	//isFirst := int64(0)
	gameId := "1601012"
	apiUrl := "https://api.x1skf.com/game-api/lucky-clover/v2/Spin" //如果的第一次录数据,要先获取spin 请求url
	cs := "0.2"                                                     //如果的第一次录数据,要先获取spin 请求参数的 cs
	ml := "5"                                                       //如果的第一次录数据,要先获取spin 请求参数的 ml
	atk := "WDLXH36A-001A-Q913-T8J6-L94E7U0ZY09M"                   //如果的第一次录数据,要先获取spin 请求参数的 atk
	lastId := "1955549415242483202"                                 //如果的第一次录数据,要先获取spin结果的 sid

	roundID := int64(1)
	transactionID := int64(1)
	dsn := "root:@tcp(127.0.0.1:4000)/testSpn?charset=utf8mb4&parseTime=True&loc=Local"
	//dsn := "root:@tcp(192.168.31.55:4000)/testSpn?charset=utf8mb4&parseTime=True&loc=Local"
	//dsn := "root:123456@tcp(127.0.0.1:3306)/testSpn?charset=utf8mb4&parseTime=True&loc=Local"
	//dsn := "2DfC69Eu3KTxwfq.root:Xbnwj5ZCsFrsqtcG@tcp(gateway01.ap-northeast-1.prod.aws.tidbcloud.com:4000)/testSpn?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
		fmt.Println(db)
	}
	// 创建3秒间隔的定时器
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop() // 确保退出时释放资源

	for {
		select {
		case <-ticker.C:
			// 执行业务逻辑
			// 查询最新记录
			var latestRecord ControlSpinRecords
			result := db.Model(&ControlSpinRecords{}).Where("game_id = '" + gameId + "'").Order("created_at DESC").First(&latestRecord)
			if result.Error != nil {
				if result.Error == gorm.ErrRecordNotFound {
					//isFirst = 1
					fmt.Println("未找到记录")
				} else {
					log.Fatalf("查询失败: %v", result.Error)
					return
				}
			}

			fmt.Printf("已经执行局数:%d  ", latestRecord.RoundID)
			if latestRecord.RoundID > 0 && latestRecord.NextStatus == 0 {
				fmt.Println("记录异常!!!")
				return
			}

			// 检查停止条件
			if latestRecord.RoundID >= 10211 && latestRecord.NextStatus == 1 {
				fmt.Println("达到终止条件，RoundID >= 10211 而且最后一条记录的nest status等于1")
				return
			}

			if latestRecord.RoundID > 0 {
				//设置 roundID 和 transactionID
				if latestRecord.NextStatus == 1 {
					fmt.Printf("上一局的nextStatus:%d  ", latestRecord.NextStatus)
					roundID = latestRecord.RoundID + 1
					transactionID = 1
				} else {
					fmt.Printf("上一局的nextStatus2:%d  ", latestRecord.NextStatus)
					transactionID = latestRecord.TransactionID + 1
				}

				//设置 lastId (请求id)
				lastId = xconv.String(jsonUtils.GetField(string(latestRecord.DataJSON), "dt.si.sid"))
			}
			apiRe, err := callExternalAPI(apiUrl, cs, ml, lastId, atk)
			if err != nil {
				log.Fatalf("callExternalAPI err: %v", err.Error())
				return
			}

			info := ControlSpinRecords{
				GameID:    gameId,
				GameMod:   "0",
				CreatedAt: time.Now().UnixMilli(),
			}
			//生成唯一ID
			u, _ := uuid.NewV4()
			info.ID = u.String()

			// 保存记录到数据库
			//nst := jsonUtils.GetField(string(apiRe), "dt.si.nst")
			info.DataJSON = string(apiRe)
			//info.TotalRewardMulti = xconv.Float64(jsonUtils.GetField(string(apiRe), "dt.si.tw")) //数据有问题,优化成下面的逻辑
			info.RewardMulti = xconv.Float64(jsonUtils.GetField(string(apiRe), "dt.si.ctw"))
			info.GameStatus = xconv.Int64(jsonUtils.GetField(string(apiRe), "dt.si.st"))
			info.NextStatus = xconv.Int64(jsonUtils.GetField(string(apiRe), "dt.si.nst"))
			info.RoundID = roundID
			info.TransactionID = transactionID

			if roundID == latestRecord.RoundID {
				totalRewardMulti := info.RewardMulti + latestRecord.TotalRewardMulti
				info.TotalRewardMulti = totalRewardMulti
			} else {
				info.TotalRewardMulti = info.RewardMulti
			}

			//fmt.Println(xconv.Float64(jsonUtils.GetField(string(apiRe), "dt.si.aw")), jsonUtils.GetField(string(apiRe), "dt.si.sid"), jsonUtils.GetField(string(apiRe), "dt.si.psid"))
			db.Create(&info)

			fmt.Printf("任务执行完成，当前局数: %d\n", info.RoundID)
		}
	}
}

// 调用外部API
func callExternalAPI(apiUrl, cs, ml, lastId, atk string) (string, error) {
	//apiUrl := "https://api.x1skf.com/game-api/fortune-tiger/v2/Spin"

	// 构建请求参数
	params := SpinRequest{
		CS:  cs,
		ML:  ml,
		PF:  "4",
		ID:  lastId,
		WK:  "0_C",
		BTT: "1",
		ATK: atk,
	}

	// 转换为URL编码表单
	formData := url.Values{}
	formData.Set("cs", params.CS)
	formData.Set("ml", params.ML)
	formData.Set("pf", params.PF)
	formData.Set("id", params.ID)
	formData.Set("wk", params.WK)
	formData.Set("btt", params.BTT)
	formData.Set("atk", params.ATK)

	// 创建请求
	req, err := http.NewRequest("POST", apiUrl, bytes.NewBufferString(formData.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

/*
func doBusinessLogic(gameId string) {
	isFirst := int64(0)
	//gameId := "126"
	roundID := int64(1)
	transactionID := int64(1)
	lastId := "1953338937124604420" //如果的第一次录数据,要先获取spin结果的 sid
	dsn := "root:@tcp(192.168.31.55:4000)/testSpn?charset=utf8mb4&parseTime=True&loc=Local"
	//dsn := "root:123456@tcp(127.0.0.1:3306)/testSpn?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
		fmt.Println(db)
	}

	// 查询最新记录
	var latestRecord ControlSpinRecords
	result := db.Model(&ControlSpinRecords{}).Order("created_at DESC").First(&latestRecord)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			isFirst = 1
			fmt.Println("未找到记录")
		} else {
			log.Fatalf("查询失败: %v", result.Error)
			return
		}
	}

	if isFirst != 1 {
		//设置 roundID
		if latestRecord.NextStatus == 1 {
			roundID = latestRecord.RoundID + 1
		} else {
			roundID = latestRecord.RoundID
		}

		//设置 transactionID
		transactionID = latestRecord.TransactionID + 1

		//设置 lastId (请求id)
		lastId = xconv.String(jsonUtils.GetField(string(latestRecord.DataJSON), "dt.si.sid"))
	}

	apiRe, err := callExternalAPI(lastId)
	if err != nil {
		log.Fatalf("callExternalAPI err: %v", err.Error())
		return
	}

	info := ControlSpinRecords{
		GameID:    gameId,
		GameMod:   "0",
		CreatedAt: time.Now().UnixMilli(),
	}
	//生成唯一ID
	u, _ := uuid.NewV4()
	info.ID = u.String()

	// 保存记录到数据库
	nst := jsonUtils.GetField(string(apiRe), "dt.si.nst")
	info.DataJSON = string(apiRe)
	info.TotalRewardMulti = xconv.Float64(jsonUtils.GetField(string(apiRe), "dt.si.aw"))
	info.RewardMulti = xconv.Float64(jsonUtils.GetField(string(apiRe), "dt.si.ctw"))
	info.GameStatus = xconv.Int64(jsonUtils.GetField(string(apiRe), "dt.si.st"))
	info.NextStatus = xconv.Int64(jsonUtils.GetField(string(apiRe), "dt.si.nst"))
	info.RoundID = roundID
	info.TransactionID = transactionID

	//fmt.Println(xconv.Float64(jsonUtils.GetField(string(apiRe), "dt.si.aw")), jsonUtils.GetField(string(apiRe), "dt.si.sid"), jsonUtils.GetField(string(apiRe), "dt.si.psid"))
	if nst == "1" {
		db.Create(&info)
		transactionID = 1
		roundID++
	} else {
		info.TransactionID = transactionID
		db.Create(&info)
		transactionID++
	}

}*/
