package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/liaoran123/sfsDb/engine"
	"github.com/liaoran123/sfsDb/storage"
)

// 工业设备数据结构
type DeviceData struct {
	DeviceID    int       `json:"device_id"`   // 设备ID
	Timestamp   time.Time `json:"timestamp"`   // 时间戳
	Temperature float64   `json:"temperature"` // 温度
	Humidity    float64   `json:"humidity"`    // 湿度
	Pressure    float64   `json:"pressure"`    // 压力
	Vibration   float64   `json:"vibration"`   // 振动
	Status      string    `json:"status"`      // 设备状态
}

// 模拟设备数据采集
func collectDeviceData(deviceID int) DeviceData {
	return DeviceData{
		DeviceID:    deviceID,
		Timestamp:   time.Now(),
		Temperature: 20 + rand.Float64()*20,   // 20-40度
		Humidity:    40 + rand.Float64()*40,   // 40-80%
		Pressure:    1000 + rand.Float64()*50, // 1000-1050hPa
		Vibration:   rand.Float64() * 10,      // 0-10mm/s
		Status:      "normal",                 // 正常状态
	}
}

func main() {
	// 初始化随机数生成器 - 从 Go 1.20 开始，rand 包会自动初始化

	fmt.Println("工业网关数据采集与存储示例")
	fmt.Println("===========================")

	// 1. 初始化数据库
	fmt.Println("\n1. 初始化数据库")
	dbManager := storage.GetDBManager()
	_, err := dbManager.OpenDB("./industrial_gateway_db")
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

	// 6. 模拟数据采集和存储
	fmt.Println("\n6. 模拟数据采集和存储")
	deviceCount := 5                          // 设备数量
	dataPoints := 10                          // 每个设备采集的数据点数量
	collectInterval := 100 * time.Millisecond // 采集间隔

	for deviceID := 1; deviceID <= deviceCount; deviceID++ {
		fmt.Printf("\n采集设备 %d 的数据...\n", deviceID)
		for i := 0; i < dataPoints; i++ {
			// 采集设备数据
			data := collectDeviceData(deviceID)

			// 转换为map格式插入数据库
			dataMap := map[string]any{
				"device_id":   data.DeviceID,
				"timestamp":   data.Timestamp,
				"temperature": data.Temperature,
				"humidity":    data.Humidity,
				"pressure":    data.Pressure,
				"vibration":   data.Vibration,
				"status":      data.Status,
			}

			// 插入数据
			_, err := deviceTable.Insert(&dataMap)
			if err != nil {
				fmt.Printf("插入数据失败: %v\n", err)
				return
			}

			// 打印采集的数据
			fmt.Printf("  设备%d - 温度: %.2f°C, 湿度: %.2f%%, 压力: %.2fhPa, 振动: %.2fmm/s\n",
				data.DeviceID, data.Temperature, data.Humidity, data.Pressure, data.Vibration)

			// 模拟采集间隔
			time.Sleep(collectInterval)
		}
	}

	// 7. 查询设备数据
	fmt.Println("\n7. 查询设备数据")
	queryDeviceID := 1
	fmt.Printf("查询设备 %d 的所有数据:\n", queryDeviceID)

	iter, err := deviceTable.Search(&map[string]any{"device_id": queryDeviceID})
	defer iter.Release()
	if err != nil {
		fmt.Printf("搜索失败: %v\n", err)
		return
	}

	records := iter.GetRecordSet(true)
	defer records.Release()

	fmt.Printf("设备 %d 共有 %d 条数据记录\n", queryDeviceID, len(records))
	for i, record := range records {
		if i < 3 { // 只显示前3条
			timestamp := record["timestamp"].(time.Time)
			temperature := record["temperature"].(float64)
			humidity := record["humidity"].(float64)
			pressure := record["pressure"].(float64)
			vibration := record["vibration"].(float64)
			status := record["status"].(string)

			fmt.Printf("  记录 %d: 时间: %s, 温度: %.2f°C, 湿度: %.2f%%, 压力: %.2fhPa, 振动: %.2fmm/s, 状态: %s\n",
				i+1, timestamp.Format("2006-01-02 15:04:05"), temperature, humidity, pressure, vibration, status)
		}
	}

	// 8. 统计分析
	fmt.Println("\n8. 统计分析")
	fmt.Println("所有设备数据统计:")

	allIter, err := deviceTable.Search(&map[string]any{})
	defer allIter.Release()
	if err != nil {
		fmt.Printf("搜索失败: %v\n", err)
		return
	}

	allRecords := allIter.GetRecordSet(true)
	defer allRecords.Release()

	totalRecords := len(allRecords)
	totalTemperature := 0.0
	totalHumidity := 0.0
	totalPressure := 0.0
	totalVibration := 0.0

	for _, record := range allRecords {
		totalTemperature += record["temperature"].(float64)
		totalHumidity += record["humidity"].(float64)
		totalPressure += record["pressure"].(float64)
		totalVibration += record["vibration"].(float64)
	}

	if totalRecords > 0 {
		avgTemperature := totalTemperature / float64(totalRecords)
		avgHumidity := totalHumidity / float64(totalRecords)
		avgPressure := totalPressure / float64(totalRecords)
		avgVibration := totalVibration / float64(totalRecords)

		fmt.Printf("总记录数: %d\n", totalRecords)
		fmt.Printf("平均温度: %.2f°C\n", avgTemperature)
		fmt.Printf("平均湿度: %.2f%%\n", avgHumidity)
		fmt.Printf("平均压力: %.2fhPa\n", avgPressure)
		fmt.Printf("平均振动: %.2fmm/s\n", avgVibration)
	}

	// 9. 清理测试数据
	fmt.Println("\n9. 清理测试数据")
	// 注意：sfsDb 目前不支持 Truncate 方法，这里注释掉
	// 实际应用中，可以使用 Delete 方法删除数据，或直接删除数据库文件
	fmt.Println("测试数据保留在数据库中")

	fmt.Println("\n示例运行完成！")
}
