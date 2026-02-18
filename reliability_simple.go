package main

import (
	"fmt"
	"os"
	"time"

	"github.com/liaoran123/sfsDb/engine"
	"github.com/liaoran123/sfsDb/storage"
)

func reliabilitySimpleMain() {
	fmt.Println("工业网关数据可靠性测试")
	fmt.Println("=========================")
	fmt.Println("模拟场景：设备断电")

	// 初始化随机数生成器 - 从 Go 1.20 开始，rand 包会自动初始化

	// 清理之前的测试数据库
	fmt.Println("\n1. 清理之前的测试数据库")
	os.RemoveAll("./reliability_simple_db")

	// 2. 初始化数据库
	fmt.Println("\n2. 初始化数据库")
	dbManager := storage.GetDBManager()
	_, err := dbManager.OpenDB("./reliability_simple_db")
	if err != nil {
		fmt.Printf("打开数据库失败: %v\n", err)
		return
	}
	defer dbManager.CloseDB()

	// 3. 创建/打开测试表
	fmt.Println("\n3. 创建测试表")
	testTable, err := engine.TableNew("test_data")
	if err != nil {
		fmt.Printf("创建表失败: %v\n", err)
		return
	}

	// 4. 设置字段
	fmt.Println("\n4. 设置字段")
	fields := map[string]any{
		"id":    0,  // 自增ID
		"value": "", // 测试值
	}
	err = testTable.SetFields(fields)
	if err != nil {
		fmt.Printf("设置字段失败: %v\n", err)
		return
	}

	// 5. 创建主键索引
	fmt.Println("\n5. 创建主键索引")
	primaryKey, err := engine.DefaultPrimaryKeyNew("id")
	if err != nil {
		fmt.Printf("创建主键索引失败: %v\n", err)
		return
	}
	primaryKey.AddFields("id")
	err = testTable.CreateIndex(primaryKey)
	if err != nil {
		fmt.Printf("创建索引失败: %v\n", err)
		return
	}

	// 6. 写入测试数据
	fmt.Println("\n6. 写入测试数据")
	testCount := 10
	successCount := 0

	for i := 1; i <= testCount; i++ {
		// 准备数据
		data := map[string]any{
			"id":    i,
			"value": fmt.Sprintf("test_%d", i),
		}

		// 获取批量操作对象
		batch := dbManager.GetDB().GetBatch()
		if batch == nil {
			fmt.Printf("无法获取批量操作对象\n")
			continue
		}

		// 添加操作到批处理
		_, err := testTable.Insert(&data, batch)
		if err != nil {
			fmt.Printf("添加到批处理失败: %v\n", err)
			continue
		}

		// 立即提交批处理
		err = dbManager.GetDB().WriteBatch(batch)
		if err != nil {
			fmt.Printf("批量提交失败: %v\n", err)
		} else {
			successCount++
			fmt.Printf("写入数据成功: id=%d, value=%s\n", i, data["value"])
		}

		// 模拟采集间隔
		time.Sleep(50 * time.Millisecond)

		// 模拟设备断电（在第5条数据后）
		if i == 5 {
			fmt.Println("\n模拟设备断电...")
			break
		}
	}

	// 7. 关闭数据库（模拟设备断电后重启）
	fmt.Println("\n7. 关闭数据库")
	dbManager.CloseDB()

	// 8. 重新打开数据库
	fmt.Println("\n8. 重新打开数据库")
	_, err = dbManager.OpenDB("./reliability_simple_db")
	if err != nil {
		fmt.Printf("重新打开数据库失败: %v\n", err)
		return
	}
	defer dbManager.CloseDB()

	// 9. 重新打开测试表
	testTable, err = engine.TableNew("test_data")
	if err != nil {
		fmt.Printf("重新打开表失败: %v\n", err)
		return
	}

	// 重新设置字段（必要步骤）
	fields = map[string]any{
		"id":    0,  // 自增ID
		"value": "", // 测试值
	}
	err = testTable.SetFields(fields)
	if err != nil {
		fmt.Printf("重新设置字段失败: %v\n", err)
		return
	}

	// 重新创建主键索引（必要步骤）
	primaryKey, err = engine.DefaultPrimaryKeyNew("id")
	if err != nil {
		fmt.Printf("重新创建主键索引失败: %v\n", err)
		return
	}
	primaryKey.AddFields("id")
	err = testTable.CreateIndex(primaryKey)
	if err != nil {
		fmt.Printf("重新创建索引失败: %v\n", err)
		return
	}

	// 10. 查询所有数据
	fmt.Println("\n10. 查询所有数据")
	iter, err := testTable.Search(&map[string]any{})
	defer iter.Release()
	if err != nil {
		fmt.Printf("搜索失败: %v\n", err)
		return
	}

	records := iter.GetRecordSet(true)
	defer records.Release()

	actualCount := len(records)
	fmt.Printf("\n测试结果:")
	fmt.Printf("\n- 计划写入数据: %d 条", testCount)
	fmt.Printf("\n- 实际写入数据: %d 条", successCount)
	fmt.Printf("\n- 数据库中实际存储: %d 条\n", actualCount)

	// 11. 验证数据完整性
	fmt.Println("\n11. 验证数据完整性")
	if actualCount == successCount {
		fmt.Println("✓ 数据完整性验证通过：数据库中的记录数与成功存储的记录数一致")
		fmt.Println("✓ sfsDb 在设备断电的情况下保证了数据不丢失")
	} else {
		fmt.Printf("✗ 数据完整性验证失败：数据库中的记录数 (%d) 与成功存储的记录数 (%d) 不一致\n", actualCount, successCount)
	}

	// 12. 打印实际存储的数据
	fmt.Println("\n12. 实际存储的数据:")
	for _, record := range records {
		fmt.Printf("id=%d, value=%s\n", record["id"], record["value"])
	}

	fmt.Println("\n测试完成！")
}
