// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "forge-std/Test.sol";
import "../contracts/manager/Candel/CandleFactoryV3.sol";
import "../contracts/manager/Candel/CandleManagerV3.sol";
import "../contracts/struct/CandleStruct.sol"; // Đảm bảo đường dẫn đúng

contract CandleFactoryV3Test is Test {
    CandleFactoryV3 factory;

    string constant SYMBOL = "BTCUSDT";
    string constant INTERVAL = "1m";

    CandleRecord sampleCandle;

    function setUp() public {
        factory = new CandleFactoryV3();

        // Cấu hình dữ liệu nến mẫu
        sampleCandle = CandleRecord({
            openTime: 1723104000000, // giả sử timestamp ms
            openPrice: 1000,
            highPrice: 1100,
            lowPrice: 900,
            closePrice: 1050,
            volume: 123,
            closeTime: 1723104060000,
            quoteAssetVolume: 200,
            numberOfTrades: 10,
            takerBuyBaseVolume: 50,
            takerBuyQuoteVolume: 100,
            unused: 0,
            isClose: true
        });
    }

    function testCreateAndReadCandle() public {
        // Expect event ShardCreated + KlineCreated

        vm.expectEmit(true, false, false, false);
        emit CandleFactoryV3.KlineCreated(
            sampleCandle.openTime,
            sampleCandle.openPrice,
            sampleCandle.highPrice,
            sampleCandle.lowPrice,
            sampleCandle.closePrice,
            sampleCandle.volume,
            sampleCandle.closeTime,
            sampleCandle.quoteAssetVolume,
            sampleCandle.numberOfTrades,
            sampleCandle.takerBuyBaseVolume,
            sampleCandle.takerBuyQuoteVolume,
            sampleCandle.isClose
        );

        factory.createCandle(SYMBOL, INTERVAL, sampleCandle);

        // Lấy danh sách timeKey
        uint64[] memory timeKeys = factory.getAllTimeKeys(SYMBOL, INTERVAL);
        assertEq(timeKeys.length, 1);

        // Lấy address CandleManager
        address managerAddr = factory.getAddressManager(SYMBOL, INTERVAL, sampleCandle.openTime);
        assertTrue(managerAddr != address(0));

        // Lấy Candle từ CandleManager
        CandleManagerV3 manager = CandleManagerV3(managerAddr);
        CandleRecord[] memory candles = manager.getCandles();
        assertEq(candles.length, 1);
        assertEq(candles[0].openPrice, 1000);
    }

    function testInitCandle() public {
        factory.createCandle(SYMBOL, INTERVAL, sampleCandle);

        address[] memory managers = factory.initCandle(SYMBOL, INTERVAL);
        assertEq(managers.length, 1);
        assertTrue(managers[0] != address(0));
    }

    function testGetAllAddressInRange() public {
        factory.createCandle(SYMBOL, INTERVAL, sampleCandle);

        uint64 startTime = sampleCandle.openTime;
        uint64 endTime = sampleCandle.openTime + 60000; // +1m

        address[] memory addrs = factory.getAllAddressInRange(SYMBOL, INTERVAL, startTime, endTime);
        assertEq(addrs.length, 1);
        assertTrue(addrs[0] != address(0));
    }

    function testDuplicateCandleReverts() public {
        factory.createCandle(SYMBOL, INTERVAL, sampleCandle);

        address managerAddr = factory.getAddressManager(SYMBOL, INTERVAL, sampleCandle.openTime);
        CandleManagerV3 manager = CandleManagerV3(managerAddr);

        vm.expectRevert("Duplicate timestamp");
        vm.prank(address(factory));
        manager.addCandle(sampleCandle);
    }

    function testFetchLimit() public {
        for (uint64 i = 0; i < 5; i++) {
            CandleRecord memory c = sampleCandle;
            c.openTime += i * 60000;
            c.closeTime += i * 60000;
            factory.createCandle(SYMBOL, INTERVAL, c);
        }

        address managerAddr = factory.getAddressManager(SYMBOL, INTERVAL, sampleCandle.openTime);
        CandleManagerV3 manager = CandleManagerV3(managerAddr);

        CandleRecord[] memory limited = manager.fetchCandlesFromManagers(2);
        assertEq(limited.length, 2);
    }
}
