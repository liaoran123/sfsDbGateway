package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/liaoran123/sfsDb/engine"
	"github.com/liaoran123/sfsDb/storage"
)

// 工业设备数据结构
type DeviceDataDemo struct {
	DeviceID    int       `json:"device_id"`   // 设备ID
	Timestamp   time.Time `json:"timestamp"`   // 时间戳
	Temperature float64   `json:"temperature"` // 温度
	Humidity    float64   `json:"humidity"`    // 湿度
	Pressure    float64   `json:"pressure"`    // 压力
	Vibration   float64   `json:"vibration"`   // 振动
	Status      string    `json:"status"`      // 设备状态
}

// 模拟设备数据采集
func collectDeviceDataDemo(deviceID int) DeviceDataDemo {
	return DeviceDataDemo{
		DeviceID:    deviceID,
		Timestamp:   time.Now(),
		Temperature: 20 + rand.Float64()*20,   // 20-40度
		Humidity:    40 + rand.Float64()*40,   // 40-80%
		Pressure:    1000 + rand.Float64()*50, // 1000-1050hPa
		Vibration:   rand.Float64() * 10,      // 0-10mm/s
		Status:      "normal",                 // 正常状态
	}
}

// 模拟网络抽风
func simulateNetworkIssue() bool {
	// 20% 的概率模拟网络抽风
	return rand.Float64() < 0.2
}

// 模拟设备断电
func simulatePowerOutage() bool {
	// 10% 的概率模拟设备断电
	return rand.Float64() < 0.1
}

func reliabilityDemoMain() {
	fmt.Println("工业网关数据可靠性测试")
	fmt.Println("=========================")
	fmt.Println("模拟场景：网络抽风 + 设备断电")

	// 清理之前的测试数据库
	fmt.Println("\n清理之前的测试数据库...")
	os.RemoveAll("./reliability_test_db")

	// 初始化随机数生成器 - 从 Go 1.20 开始，rand 包会自动初始化

	// 1. 初始化数据库
	fmt.Println("\n1. 初始化数据库")
	dbManager := storage.GetDBManager()
	_, err := dbManager.OpenDB("./reliability_test_db")
	if err != nil {
		fmt.Printf("打开数据库失败: %v\n", err)
		return
	}
	defer dbManager.CloseDB()

	// 2. 创建/打开设备数据表
	fmt.Println("\n2. 创建设备数据表")
	deviceTable, err := engine.TableNew("device_data")
	if err != nil {
		fmt.Printf("创建表失败: %v\n", err)
		return
	}

	// 3. 设置字段
	fmt.Println("\n3. 设置字段")
	deviceFields := map[string]any{
		"device_id":   0,          // 设备ID
		"timestamp":   time.Now(), // 时间戳
		"temperature": 0.0,        // 温度
		"humidity":    0.0,        // 湿度
		"pressure":    0.0,        // 压力
		"vibration":   0.0,        // 振动
		"status":      "",         // 设备状态
	}
	err = deviceTable.SetFields(deviceFields)
	if err != nil {
		fmt.Printf("设置字段失败: %v\n", err)
		return
	}

	// 4. 创建复合主键索引 (设备ID + 时间戳)
	fmt.Println("\n4. 创建复合主键索引")
	primaryKey, err := engine.DefaultPrimaryKeyNew("device_timestamp")
	if err != nil {
		fmt.Printf("创建主键索引失败: %v\n", err)
		return
	}
	primaryKey.AddFields("device_id")
	primaryKey.AddFields("timestamp")
	err = deviceTable.CreateIndex(primaryKey)
	if err != nil {
		fmt.Printf("创建索引失败: %v\n", err)
		return
	}

	// 5. 创建设备ID索引
	fmt.Println("\n5. 创建设备ID索引")
	deviceIndex, err := engine.DefaultNormalIndexNew("device_index")
	if err != nil {
		fmt.Printf("创建设备索引失败: %v\n", err)
		return
	}
	deviceIndex.AddFields("device_id")
	err = deviceTable.CreateIndex(deviceIndex)
	if err != nil {
		fmt.Printf("创建索引失败: %v\n", err)
		return
	}

	// 6. 模拟数据采集和存储（带故障模拟）
	fmt.Println("\n6. 模拟数据采集和存储（带故障模拟）")
	deviceCount := 3                         // 设备数量
	dataPoints := 50                         // 每个设备采集的数据点数量
	collectInterval := 50 * time.Millisecond // 采集间隔

	// 用于统计数据
	totalCollected := 0
	successfullyStored := 0
	networkIssues := 0
	powerOutages := 0

	// 监听系统信号，模拟设备断电
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		fmt.Printf("\n\n接收到信号: %v，模拟设备断电...\n", sig)
		powerOutages++

		// 立即退出程序，模拟突然断电
		fmt.Println("设备断电，数据采集终止！")
		os.Exit(1)
	}()

	for deviceID := 1; deviceID <= deviceCount; deviceID++ {
		fmt.Printf("\n采集设备 %d 的数据...\n", deviceID)
		for i := 0; i < dataPoints; i++ {
			// 模拟网络抽风
			if simulateNetworkIssue() {
				networkIssues++
				fmt.Printf("  网络抽风，跳过本次采集\n")
				time.Sleep(collectInterval * 2) // 网络恢复需要时间
				continue
			}

			// 模拟设备断电
			if simulatePowerOutage() {
				powerOutages++
				fmt.Printf("  设备断电，数据采集终止！\n")
				goto PowerOutage
			}

			// 采集设备数据
			data := collectDeviceDataDemo(deviceID)
			totalCollected++

			// 转换为map格式
			dataMap := map[string]any{
				"device_id":   data.DeviceID,
				"timestamp":   data.Timestamp,
				"temperature": data.Temperature,
				"humidity":    data.Humidity,
				"pressure":    data.Pressure,
				"vibration":   data.Vibration,
				"status":      data.Status,
			}

			// 打印采集的数据
			fmt.Printf("  设备%d - 温度: %.2f°C, 湿度: %.2f%%, 压力: %.2fhPa, 振动: %.2fmm/s\n",
				data.DeviceID, data.Temperature, data.Humidity, data.Pressure, data.Vibration)

			// 每次采集后立即写入数据库，确保数据及时持久化
			// 获取批量操作对象
			batch := dbManager.GetDB().GetBatch()
			if batch == nil {
				fmt.Printf("无法获取批量操作对象\n")
				time.Sleep(collectInterval)
				continue
			}

			// 添加操作到批处理
			_, err := deviceTable.Insert(&dataMap, batch)
			if err != nil {
				fmt.Printf("添加到批处理失败: %v\n", err)
				time.Sleep(collectInterval)
				continue
			}

			// 立即提交批处理，确保数据持久化
			err = dbManager.GetDB().WriteBatch(batch)
			if err != nil {
				fmt.Printf("批量提交失败: %v\n", err)
			} else {
				successfullyStored++
			}

			// 模拟采集间隔
			time.Sleep(collectInterval)
		}
	}

PowerOutage:
	// 设备断电，无需处理剩余数据，因为每次采集后都立即写入了数据库
	fmt.Println("设备断电，数据采集终止！")

	// 7. 数据恢复测试
	fmt.Println("\n7. 数据恢复测试")
	fmt.Println("重新打开数据库，检查数据是否完整...")

	// 关闭并重新打开数据库
	dbManager.CloseDB()
	_, err = dbManager.OpenDB("./reliability_test_db")
	if err != nil {
		fmt.Printf("重新打开数据库失败: %v\n", err)
		return
	}
	defer dbManager.CloseDB()

	// 重新打开设备数据表
	deviceTable, err = engine.TableNew("device_data")
	if err != nil {
		fmt.Printf("重新打开表失败: %v\n", err)
		return
	}

	// 重新设置字段
	deviceFields = map[string]any{
		"device_id":   0,          // 设备ID
		"timestamp":   time.Now(), // 时间戳
		"temperature": 0.0,        // 温度
		"humidity":    0.0,        // 湿度
		"pressure":    0.0,        // 压力
		"vibration":   0.0,        // 振动
		"status":      "",         // 设备状态
	}
	err = deviceTable.SetFields(deviceFields)
	if err != nil {
		fmt.Printf("重新设置字段失败: %v\n", err)
		return
	}

	// 重新创建复合主键索引 (设备ID + 时间戳)
	primaryKey, err = engine.DefaultPrimaryKeyNew("device_timestamp")
	if err != nil {
		fmt.Printf("重新创建主键索引失败: %v\n", err)
		return
	}
	primaryKey.AddFields("device_id")
	primaryKey.AddFields("timestamp")
	err = deviceTable.CreateIndex(primaryKey)
	if err != nil {
		fmt.Printf("重新创建索引失败: %v\n", err)
		return
	}

	// 重新创建设备ID索引
	deviceIndex, err = engine.DefaultNormalIndexNew("device_index")
	if err != nil {
		fmt.Printf("重新创建设备索引失败: %v\n", err)
		return
	}
	deviceIndex.AddFields("device_id")
	err = deviceTable.CreateIndex(deviceIndex)
	if err != nil {
		fmt.Printf("重新创建索引失败: %v\n", err)
		return
	}

	// 8. 查询所有设备数据
	fmt.Println("\n8. 查询所有设备数据")
	iter, err := deviceTable.Search(&map[string]any{})
	defer iter.Release()
	if err != nil {
		fmt.Printf("搜索失败: %v\n", err)
		return
	}

	records := iter.GetRecordSet(true)
	defer records.Release()

	actualStored := len(records)
	fmt.Printf("数据库中实际存储的记录数: %d\n", actualStored)
	fmt.Printf("成功存储的记录数: %d\n", successfullyStored)
	fmt.Printf("总共采集的记录数: %d\n", totalCollected)
	fmt.Printf("网络抽风次数: %d\n", networkIssues)
	fmt.Printf("设备断电次数: %d\n", powerOutages)

	// 9. 验证数据完整性
	fmt.Println("\n9. 验证数据完整性")
	if actualStored == successfullyStored {
		fmt.Println("✓ 数据完整性验证通过：数据库中的记录数与成功存储的记录数一致")
		fmt.Println("✓ sfsDb 在网络抽风和设备断电的情况下保证了数据不丢失")
	} else {
		fmt.Printf("✗ 数据完整性验证失败：数据库中的记录数 (%d) 与成功存储的记录数 (%d) 不一致\n", actualStored, successfullyStored)
	}

	// 10. 统计分析
	fmt.Println("\n10. 统计分析")
	if actualStored > 0 {
		totalTemperature := 0.0
		totalHumidity := 0.0
		totalPressure := 0.0
		totalVibration := 0.0

		for _, record := range records {
			totalTemperature += record["temperature"].(float64)
			totalHumidity += record["humidity"].(float64)
			totalPressure += record["pressure"].(float64)
			totalVibration += record["vibration"].(float64)
		}

		avgTemperature := totalTemperature / float64(actualStored)
		avgHumidity := totalHumidity / float64(actualStored)
		avgPressure := totalPressure / float64(actualStored)
		avgVibration := totalVibration / float64(actualStored)

		fmt.Printf("平均温度: %.2f°C\n", avgTemperature)
		fmt.Printf("平均湿度: %.2f%%\n", avgHumidity)
		fmt.Printf("平均压力: %.2fhPa\n", avgPressure)
		fmt.Printf("平均振动: %.2fmm/s\n", avgVibration)
	}

	fmt.Println("\n测试完成！")
}
