package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/liaoran123/sfsDb/engine"
	"github.com/liaoran123/sfsDb/storage"
)

// 工业设备数据结构
type IndustrialDeviceData struct {
	DeviceID    int       `json:"device_id"`   // 设备ID
	Timestamp   time.Time `json:"timestamp"`   // 时间戳
	Temperature float64   `json:"temperature"` // 温度
	Humidity    float64   `json:"humidity"`    // 湿度
	Pressure    float64   `json:"pressure"`    // 压力
	Vibration   float64   `json:"vibration"`   // 振动
	Status      string    `json:"status"`      // 设备状态
	Sequence    int       `json:"sequence"`    // 数据序号
}

// 全局变量
var (
	dbManager      *storage.DBManager
	deviceTable    *engine.Table
	dataCounter    int                       // 数据计数器
	counterMutex   sync.Mutex                // 计数器互斥锁
	networkOnline  bool                      // 网络状态
	dataUploadChan chan IndustrialDeviceData // 数据上传通道
	wg             sync.WaitGroup            // 等待组
)

// 模拟设备数据采集
func collectIndustrialDeviceData(deviceID int) IndustrialDeviceData {
	counterMutex.Lock()
	seq := dataCounter
	dataCounter++
	counterMutex.Unlock()

	return IndustrialDeviceData{
		DeviceID:    deviceID,
		Timestamp:   time.Now(),
		Temperature: 20 + rand.Float64()*20,   // 20-40度
		Humidity:    40 + rand.Float64()*40,   // 40-80%
		Pressure:    1000 + rand.Float64()*50, // 1000-1050hPa
		Vibration:   rand.Float64() * 10,      // 0-10mm/s
		Status:      "normal",                 // 正常状态
		Sequence:    seq,                      // 数据序号
	}
}

// 初始化数据库
func initDatabase() error {
	dbManager = storage.GetDBManager()
	_, err := dbManager.OpenDB("./edge_data")
	if err != nil {
		return fmt.Errorf("打开数据库失败: %v", err)
	}

	// 创建/打开设备数据表
	deviceTable, err = engine.TableNew("device_data")
	if err != nil {
		return fmt.Errorf("创建表失败: %v", err)
	}

	// 设置字段
	deviceFields := map[string]any{
		"device_id":   0,          // 设备ID
		"timestamp":   time.Now(), // 时间戳
		"temperature": 0.0,        // 温度
		"humidity":    0.0,        // 湿度
		"pressure":    0.0,        // 压力
		"vibration":   0.0,        // 振动
		"status":      "",         // 设备状态
		"sequence":    0,          // 数据序号
	}
	err = deviceTable.SetFields(deviceFields)
	if err != nil {
		return fmt.Errorf("设置字段失败: %v", err)
	}

	// 创建复合主键索引 (设备ID + 时间戳)
	primaryKey, err := engine.DefaultPrimaryKeyNew("device_timestamp")
	if err != nil {
		return fmt.Errorf("创建主键索引失败: %v", err)
	}
	primaryKey.AddFields("device_id")
	primaryKey.AddFields("timestamp")
	err = deviceTable.CreateIndex(primaryKey)
	if err != nil {
		return fmt.Errorf("创建索引失败: %v", err)
	}

	// 创建设备ID索引
	deviceIndex, err := engine.DefaultNormalIndexNew("device_index")
	if err != nil {
		return fmt.Errorf("创建设备索引失败: %v", err)
	}
	deviceIndex.AddFields("device_id")
	err = deviceTable.CreateIndex(deviceIndex)
	if err != nil {
		return fmt.Errorf("创建索引失败: %v", err)
	}

	// 创建序号索引
	seqIndex, err := engine.DefaultNormalIndexNew("sequence_index")
	if err != nil {
		return fmt.Errorf("创建序号索引失败: %v", err)
	}
	seqIndex.AddFields("sequence")
	err = deviceTable.CreateIndex(seqIndex)
	if err != nil {
		return fmt.Errorf("创建索引失败: %v", err)
	}

	return nil
}

// 写入数据到数据库
func writeDataToDB(data IndustrialDeviceData) error {
	// 转换为map格式
	dataMap := map[string]any{
		"device_id":   data.DeviceID,
		"timestamp":   data.Timestamp,
		"temperature": data.Temperature,
		"humidity":    data.Humidity,
		"pressure":    data.Pressure,
		"vibration":   data.Vibration,
		"status":      data.Status,
		"sequence":    data.Sequence,
	}

	// 获取批量操作对象
	batch := dbManager.GetDB().GetBatch()
	if batch == nil {
		return fmt.Errorf("无法获取批量操作对象")
	}

	// 添加操作到批处理
	_, err := deviceTable.Insert(&dataMap, batch)
	if err != nil {
		return fmt.Errorf("添加到批处理失败: %v", err)
	}

	// 立即提交批处理
	err = dbManager.GetDB().WriteBatch(batch)
	if err != nil {
		return fmt.Errorf("批量提交失败: %v", err)
	}

	return nil
}

// 模拟数据上传到远程服务器
func uploadDataToServer(data IndustrialDeviceData) error {
	// 模拟网络请求
	url := "http://localhost:8080/api/data"
	fmt.Printf("上传数据到 %s\n", url)
	// 在实际应用中，这里应该使用 http.Post 发送数据
	// 这里我们只做模拟
	if rand.Float64() < 0.01 { // 1% 的概率模拟上传失败
		return fmt.Errorf("上传失败: 网络错误")
	}

	fmt.Printf("✓ 数据上传成功: 设备%d, 序号%d, 时间: %s\n",
		data.DeviceID, data.Sequence, data.Timestamp.Format("15:04:05.000"))
	return nil
}

// 数据上传协程
func dataUploadWorker() {
	for data := range dataUploadChan {
		if networkOnline {
			err := uploadDataToServer(data)
			if err != nil {
				fmt.Printf("✗ 数据上传失败: %v\n", err)
				// 上传失败，重新加入通道
				dataUploadChan <- data
				time.Sleep(100 * time.Millisecond)
			}
		} else {
			// 网络离线，等待网络恢复
			time.Sleep(500 * time.Millisecond)
			dataUploadChan <- data
		}
	}
}

// 模拟网络波动
func simulateNetworkFluctuation() {
	fmt.Println("\n开始模拟网络波动...")
	for i := 0; i < 30; i++ { // 持续5分钟，每10秒一个周期
		// 断网5秒
		networkOnline = false
		fmt.Printf("%s 网络断开，数据缓存中...\n", time.Now().Format("15:04:05"))
		time.Sleep(5 * time.Second)

		// 联网5秒
		networkOnline = true
		fmt.Printf("%s 网络恢复，开始补传数据...\n", time.Now().Format("15:04:05"))
		time.Sleep(5 * time.Second)
	}
	// 最后保持联网
	networkOnline = true
	fmt.Println("网络波动模拟结束，保持网络连接")
}

// 高写入压力测试
func highPressureTest() {
	fmt.Println("\n开始高写入压力测试...")

	// 启动100个传感器模拟
	sensorCount := 100
	dataInterval := 10 * time.Millisecond

	var wg sync.WaitGroup
	for sensorID := 1; sensorID <= sensorCount; sensorID++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for {
				// 采集设备数据
				data := collectIndustrialDeviceData(id)

				// 写入数据库
				err := writeDataToDB(data)
				if err != nil {
					fmt.Printf("✗ 写入数据失败: %v\n", err)
				} else {
					// 尝试上传数据
					dataUploadChan <- data
				}

				// 模拟采集间隔
				time.Sleep(dataInterval)
			}
		}(sensorID)
	}

	wg.Wait()
}

// 监控数据库文件大小
func monitorDatabaseSize() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		fileInfo, err := os.Stat("./edge_data")
		if err != nil {
			fmt.Printf("无法获取数据库文件信息: %v\n", err)
			continue
		}

		// 计算目录大小
		size := int64(0)
		if fileInfo.IsDir() {
			entries, err := os.ReadDir("./edge_data")
			if err != nil {
				fmt.Printf("无法读取数据库目录: %v\n", err)
				continue
			}
			for _, entry := range entries {
				if !entry.IsDir() {
					info, err := entry.Info()
					if err == nil {
						size += info.Size()
					}
				}
			}
		}

		fmt.Printf("数据库文件大小: %.2f MB\n", float64(size)/1024/1024)
	}
}

// 启动模拟服务器
func startMockServer() {
	http.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	go func() {
		fmt.Println("模拟服务器启动在 http://localhost:8080")
		err := http.ListenAndServe(":8080", nil)
		if err != nil && err != http.ErrServerClosed {
			fmt.Printf("服务器启动失败: %v\n", err)
		}
	}()
}

// 数据续传测试
func dataContinuationTest() {
	fmt.Println("\n开始数据续传测试...")

	// 检查本地数据库中的数据
	iter, err := deviceTable.Search(&map[string]any{})
	if err != nil {
		fmt.Printf("搜索失败: %v\n", err)
		return
	}
	defer iter.Release()

	records := iter.GetRecordSet(true)
	defer records.Release()

	fmt.Printf("本地数据库中共有 %d 条记录\n", len(records))

	// 开始续传
	fmt.Println("开始续传积压数据...")
	for _, record := range records {
		data := IndustrialDeviceData{
			DeviceID:    record["device_id"].(int),
			Timestamp:   record["timestamp"].(time.Time),
			Temperature: record["temperature"].(float64),
			Humidity:    record["humidity"].(float64),
			Pressure:    record["pressure"].(float64),
			Vibration:   record["vibration"].(float64),
			Status:      record["status"].(string),
			Sequence:    record["sequence"].(int),
		}
		dataUploadChan <- data
	}

	fmt.Println("数据续传完成")
}

// 主测试函数
func industrialGatewayTest() {
	// 初始化
	networkOnline = true
	dataUploadChan = make(chan IndustrialDeviceData, 10000)

	// 清理之前的数据库
	fmt.Println("清理之前的数据库...")
	os.RemoveAll("./edge_data")

	// 初始化数据库
	err := initDatabase()
	if err != nil {
		fmt.Printf("初始化数据库失败: %v\n", err)
		return
	}
	defer dbManager.CloseDB()

	// 启动模拟服务器
	startMockServer()

	// 启动数据上传协程
	for i := 0; i < 5; i++ { // 5个上传协程
		go dataUploadWorker()
	}

	// 启动数据库大小监控
	go monitorDatabaseSize()

	// 第一阶段：建立基线（正常状态）
	fmt.Println("\n第一阶段：建立基线（正常状态）")
	fmt.Println("网关通电，网络连通。启动 100 个模拟传感器，以 10ms 间隔向网关写入数据。")

	// 启动高写入压力测试
	wg.Add(1)
	go func() {
		defer wg.Done()
		highPressureTest()
	}()

	// 运行10秒，建立基线
	time.Sleep(10 * time.Second)

	// 第二阶段：极限“抽网线”（网络闪断）
	fmt.Println("\n第二阶段：极限\"抽网线\"（网络闪断）")
	fmt.Println("保持传感器数据写入，手动切断网关外网，持续 5 分钟。")

	// 启动网络波动模拟
	go simulateNetworkFluctuation()

	// 运行5分钟
	time.Sleep(5 * time.Minute)

	// 第三阶段：暴力断电（电源攻击）
	fmt.Println("\n第三阶段：暴力断电（电源攻击）")
	fmt.Println("在网关疯狂写入数据时，直接拔掉电源。等待 10 秒后重新上电。")

	// 模拟断电 - 关闭数据库
	dbManager.CloseDB()
	fmt.Println("模拟断电：关闭数据库")

	// 等待10秒
	time.Sleep(10 * time.Second)

	// 模拟重新上电 - 重新打开数据库
	fmt.Println("模拟重新上电：重新打开数据库")
	_, err = dbManager.OpenDB("./edge_data")
	if err != nil {
		fmt.Printf("重新打开数据库失败: %v\n", err)
		return
	}

	// 重新打开设备数据表
	deviceTable, err = engine.TableNew("device_data")
	if err != nil {
		fmt.Printf("重新打开表失败: %v\n", err)
		return
	}

	// 重新设置字段（必要步骤）
	deviceFields := map[string]any{
		"device_id":   0,          // 设备ID
		"timestamp":   time.Now(), // 时间戳
		"temperature": 0.0,        // 温度
		"humidity":    0.0,        // 湿度
		"pressure":    0.0,        // 压力
		"vibration":   0.0,        // 振动
		"status":      "",         // 设备状态
		"sequence":    0,          // 数据序号
	}
	err = deviceTable.SetFields(deviceFields)
	if err != nil {
		fmt.Printf("重新设置字段失败: %v\n", err)
		return
	}

	// 重新创建索引（必要步骤）
	primaryKey, err := engine.DefaultPrimaryKeyNew("device_timestamp")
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

	deviceIndex, err := engine.DefaultNormalIndexNew("device_index")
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

	seqIndex, err := engine.DefaultNormalIndexNew("sequence_index")
	if err != nil {
		fmt.Printf("重新创建序号索引失败: %v\n", err)
		return
	}
	seqIndex.AddFields("sequence")
	err = deviceTable.CreateIndex(seqIndex)
	if err != nil {
		fmt.Printf("重新创建索引失败: %v\n", err)
		return
	}

	// 第四阶段：洪峰回传（续传爆发）
	fmt.Println("\n第四阶段：洪峰回传（续传爆发）")
	fmt.Println("恢复网关网络连接，开始补传积压数据。")

	// 恢复网络连接
	networkOnline = true

	// 开始数据续传
	dataContinuationTest()

	// 等待续传完成
	time.Sleep(30 * time.Second)

	// 统计结果
	fmt.Println("\n📊 测试结果统计")

	// 检查本地数据库中的数据
	iter, err := deviceTable.Search(&map[string]any{})
	if err != nil {
		fmt.Printf("搜索失败: %v\n", err)
		return
	}
	defer iter.Release()

	finalRecords := iter.GetRecordSet(true)
	defer finalRecords.Release()

	fmt.Printf("总记录数: %d\n", len(finalRecords))

	// 检查数据完整性
	if len(finalRecords) > 0 {
		// 检查序号连续性
		sequences := make(map[int]bool)
		minSeq := finalRecords[0]["sequence"].(int)
		maxSeq := finalRecords[0]["sequence"].(int)

		for _, record := range finalRecords {
			seq := record["sequence"].(int)
			sequences[seq] = true
			if seq < minSeq {
				minSeq = seq
			}
			if seq > maxSeq {
				maxSeq = seq
			}
		}

		// 检查是否有缺失的序号
		missingCount := 0
		for seq := minSeq; seq <= maxSeq; seq++ {
			if !sequences[seq] {
				missingCount++
			}
		}

		fmt.Printf("序号范围: %d - %d\n", minSeq, maxSeq)
		fmt.Printf("缺失序号数: %d\n", missingCount)

		if missingCount == 0 {
			fmt.Println("✅ 数据完整性验证通过：所有序号连续，无缺失")
		} else {
			fmt.Printf("❌ 数据完整性验证失败：有 %d 个序号缺失\n", missingCount)
		}
	}

	// 检查数据库文件大小
	fileInfo, err := os.Stat("./edge_data")
	if err == nil {
		size := int64(0)
		if fileInfo.IsDir() {
			entries, err := os.ReadDir("./edge_data")
			if err == nil {
				for _, entry := range entries {
					if !entry.IsDir() {
						info, err := entry.Info()
						if err == nil {
							size += info.Size()
						}
					}
				}
			}
		}
		fmt.Printf("数据库文件大小: %.2f MB\n", float64(size)/1024/1024)

		if float64(size)/1024/1024 < 5 {
			fmt.Println("✅ 存储占用验证通过：5分钟积压数据占用空间 < 5MB")
		} else {
			fmt.Println("❌ 存储占用验证失败：5分钟积压数据占用空间 >= 5MB")
		}
	}

	fmt.Println("\n测试完成！")

	// 等待所有协程结束
	wg.Wait()
}
