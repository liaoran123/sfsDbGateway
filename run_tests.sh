#!/bin/bash

# 工业网关测试脚本
echo "========================================"
echo "工业网关测试脚本"
echo "========================================"
echo ""

# 清理之前的数据库
echo "1. 清理之前的数据库..."
rm -rf ./edge_data
rm -rf ./reliability_test_db
rm -rf ./reliability_simple_db
rm -rf ./industrial_gateway_db
echo ""

# 运行工业网关完整测试
echo "2. 运行工业网关完整测试..."
echo "   这将执行高写入压力测试、网络波动模拟、暴力断电测试和数据续传测试"
echo "   测试过程可能需要约 6 分钟..."
go run -run industrialGatewayTest industrial_gateway_test.go
echo ""

# 运行基本示例
echo "3. 运行工业网关基本示例..."
go run main.go
echo ""

# 运行可靠性测试
echo "4. 运行简单可靠性测试..."
go run -run reliabilitySimpleMain reliability_simple.go
echo ""

echo "5. 运行完整可靠性测试..."
go run -run reliabilityDemoMain reliability_demo.go
echo ""

echo "========================================"
echo "所有测试运行完成！"
echo "========================================"
