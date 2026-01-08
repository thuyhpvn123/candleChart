// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "forge-std/Test.sol";
import "forge-std/console.sol";
import "../src/TokenMarketCapFactory.sol";
import "../src/TokenMarketCapTracker.sol";

contract TokenMarketCapTest is Test {
    TokenMarketCapFactory public factory;
    TokenMarketCapTracker public tracker;
    TokenMarketCapTracker public trackerTemplate;
    
    address public owner = address(0x1);
    address public trackerOwner = address(0x2);
    address public user = address(0x3);
    
    string constant SYMBOL = "BTC";
    string constant NAME = "Bitcoin";
    address constant TOKEN_ADDRESS = address(0x4);
    uint8 constant DECIMALS = 18;
    
    event TrackerDeployed(
        string indexed symbol,
        string name,
        address indexed tokenAddress,
        address indexed tracker,
        address owner
    );
    
    event MarketDataUpdated(
        uint256 indexed timestamp,
        uint256 marketCap,
        uint256 price,
        uint256 volume24h,
        uint256 circulatingSupply
    );

    function setUp() public {
        vm.startPrank(owner);
        
        // Deploy factory
        factory = new TokenMarketCapFactory();
        
        vm.stopPrank();
    }
    
    function testFactoryDeployment() public {
        assertNotEq(address(factory), address(0));
        assertEq(factory.owner(), owner);
        assertEq(factory.getTrackerCount(), 0);
        assertTrue(factory.trackerTemplate() != address(0));
    }
    
    function testDeployTracker() public {
        vm.startPrank(owner);
        
        // Expect TrackerDeployed event
        vm.expectEmit(true, true, true, true);
        emit TrackerDeployed(SYMBOL, NAME, TOKEN_ADDRESS, address(0), trackerOwner);
        
        address trackerAddr = factory.deployTracker(
            SYMBOL,
            NAME,
            TOKEN_ADDRESS,
            DECIMALS,
            trackerOwner
        );
        
        assertNotEq(trackerAddr, address(0));
        assertEq(factory.getTrackerCount(), 1);
        assertEq(factory.getTrackerBySymbol(SYMBOL), trackerAddr);
        assertEq(factory.getTrackerByTokenAddress(TOKEN_ADDRESS), trackerAddr);
        assertTrue(factory.isValidTracker(trackerAddr));
        assertTrue(factory.symbolExists(SYMBOL));
        
        // Test tracker initialization
        tracker = TokenMarketCapTracker(trackerAddr);
        assertEq(tracker.owner(), trackerOwner);
        assertEq(tracker.tokenSymbol(), SYMBOL);
        assertEq(tracker.tokenName(), NAME);
        assertEq(tracker.tokenAddress(), TOKEN_ADDRESS);
        assertEq(tracker.tokenDecimals(), DECIMALS);
        assertEq(tracker.factory(), address(factory));
        
        vm.stopPrank();
    }
    
    function testDeployDuplicateSymbolFails() public {
        vm.startPrank(owner);
        
        // Deploy first tracker
        factory.deployTracker(SYMBOL, NAME, TOKEN_ADDRESS, DECIMALS, trackerOwner);
        
        // Try to deploy with same symbol should fail
        vm.expectRevert("Symbol already exists");
        factory.deployTracker(SYMBOL, "Different Name", address(0x5), DECIMALS, trackerOwner);
        
        vm.stopPrank();
    }
    
    function testUpdateMarketData() public {
        // Deploy tracker
        vm.prank(owner);
        address trackerAddr = factory.deployTracker(
            SYMBOL,
            NAME,
            TOKEN_ADDRESS,
            DECIMALS,
            trackerOwner
        );
        tracker = TokenMarketCapTracker(trackerAddr);
        
        // Test data
        uint256 timestamp = block.timestamp;
        uint256 marketCap = 1000000000 * 1e18; // 1B USD
        uint256 price = 50000 * 1e18; // $50,000
        uint256 volume24h = 30000000 * 1e18; // 30M USD
        uint256 circulatingSupply = 19500000 * 1e18; // 19.5M BTC
        uint256 totalSupply = 21000000 * 1e18; // 21M BTC
        
        // Update from factory (should work)
        vm.startPrank(owner);
        vm.expectEmit(true, false, false, true);
        emit MarketDataUpdated(timestamp, marketCap, price, volume24h, circulatingSupply);
        
        tracker.updateMarketData(
            timestamp,
            marketCap,
            price,
            volume24h,
            circulatingSupply,
            totalSupply
        );
        
        // Verify data
        TokenMarketCapTracker.MarketData memory data = tracker.getMarketData(timestamp);
        assertEq(data.timestamp, timestamp);
        assertEq(data.marketCap, marketCap);
        assertEq(data.price, price);
        assertEq(data.volume24h, volume24h);
        assertEq(data.circulatingSupply, circulatingSupply);
        assertEq(data.totalSupply, totalSupply);
        
        assertEq(tracker.getDataCount(), 1);
        assertTrue(tracker.timestampExists(timestamp));
        
        vm.stopPrank();
    }
    
    function testUpdateFromTrackerOwner() public {
        // Deploy tracker
        vm.prank(owner);
        address trackerAddr = factory.deployTracker(
            SYMBOL,
            NAME,
            TOKEN_ADDRESS,
            DECIMALS,
            trackerOwner
        );
        tracker = TokenMarketCapTracker(trackerAddr);
        
        // Update from tracker owner (should work)
        vm.startPrank(trackerOwner);
        uint256 timestamp = block.timestamp;
        
        tracker.updateMarketData(
            timestamp,
            1000000000 * 1e18,
            50000 * 1e18,
            30000000 * 1e18,
            19500000 * 1e18,
            21000000 * 1e18
        );
        
        assertEq(tracker.getDataCount(), 1);
        vm.stopPrank();
    }
    
    function testUnauthorizedUpdateFails() public {
        // Deploy tracker
        vm.prank(owner);
        address trackerAddr = factory.deployTracker(
            SYMBOL,
            NAME,
            TOKEN_ADDRESS,
            DECIMALS,
            trackerOwner
        );
        tracker = TokenMarketCapTracker(trackerAddr);
        
        // Try to update from unauthorized user
        vm.startPrank(user);
        vm.expectRevert("Not authorized");
        
        tracker.updateMarketData(
            block.timestamp,
            1000000000 * 1e18,
            50000 * 1e18,
            30000000 * 1e18,
            19500000 * 1e18,
            21000000 * 1e18
        );
        
        vm.stopPrank();
    }
    
    function testBatchUpdateMarketData() public {
        // Deploy tracker
        vm.prank(owner);
        address trackerAddr = factory.deployTracker(
            SYMBOL,
            NAME,
            TOKEN_ADDRESS,
            DECIMALS,
            trackerOwner
        );
        tracker = TokenMarketCapTracker(trackerAddr);
        
        // Prepare batch data
        uint256[] memory timestamps = new uint256[](3);
        uint256[] memory marketCaps = new uint256[](3);
        uint256[] memory prices = new uint256[](3);
        uint256[] memory volumes24h = new uint256[](3);
        uint256[] memory circulatingSupplies = new uint256[](3);
        uint256[] memory totalSupplies = new uint256[](3);
        
        for (uint256 i = 0; i < 3; i++) {
            timestamps[i] = block.timestamp - (i * 3600); // 1 hour apart
            marketCaps[i] = (1000000000 + i * 10000000) * 1e18;
            prices[i] = (50000 + i * 100) * 1e18;
            volumes24h[i] = (30000000 + i * 1000000) * 1e18;
            circulatingSupplies[i] = 19500000 * 1e18;
            totalSupplies[i] = 21000000 * 1e18;
        }
        
        vm.startPrank(owner);
        tracker.batchUpdateMarketData(
            timestamps,
            marketCaps,
            prices,
            volumes24h,
            circulatingSupplies,
            totalSupplies
        );
        
        assertEq(tracker.getDataCount(), 3);
        
        // Verify first entry
        TokenMarketCapTracker.MarketData memory data = tracker.getMarketData(timestamps[0]);
        assertEq(data.marketCap, marketCaps[0]);
        assertEq(data.price, prices[0]);
        
        vm.stopPrank();
    }
    
    function testGetLatestData() public {
        // Deploy tracker and add data
        vm.prank(owner);
        address trackerAddr = factory.deployTracker(
            SYMBOL,
            NAME,
            TOKEN_ADDRESS,
            DECIMALS,
            trackerOwner
        );
        tracker = TokenMarketCapTracker(trackerAddr);
        
        // Add multiple data points
        uint256[] memory timestamps = new uint256[](3);
        timestamps[0] = block.timestamp - 7200; // 2 hours ago
        timestamps[1] = block.timestamp - 3600; // 1 hour ago
        timestamps[2] = block.timestamp; // now
        
        vm.startPrank(owner);
        for (uint256 i = 0; i < 3; i++) {
            tracker.updateMarketData(
                timestamps[i],
                (1000000000 + i * 10000000) * 1e18,
                (50000 + i * 100) * 1e18,
                30000000 * 1e18,
                19500000 * 1e18,
                21000000 * 1e18
            );
        }
        
        // Get latest should return most recent timestamp
        TokenMarketCapTracker.MarketData memory latest = tracker.getLatestData();
        assertEq(latest.timestamp, timestamps[2]);
        assertEq(latest.marketCap, (1000000000 + 2 * 10000000) * 1e18);
        
        vm.stopPrank();
    }
    
    function testGetHistoricalData() public {
        // Deploy tracker and add data
        vm.prank(owner);
        address trackerAddr = factory.deployTracker(
            SYMBOL,
            NAME,
            TOKEN_ADDRESS,
            DECIMALS,
            trackerOwner
        );
        tracker = TokenMarketCapTracker(trackerAddr);
        
        // Add historical data
        vm.startPrank(owner);
        uint256 baseTime = block.timestamp - 86400; // 24 hours ago
        for (uint256 i = 0; i < 5; i++) {
            tracker.updateMarketData(
                baseTime + (i * 3600), // Every hour
                (1000000000 + i * 1000000) * 1e18,
                (50000 + i * 10) * 1e18,
                30000000 * 1e18,
                19500000 * 1e18,
                21000000 * 1e18
            );
        }
        
        // Get historical data for middle 3 hours
        TokenMarketCapTracker.MarketData[] memory historical = tracker.getHistoricalData(
            baseTime + 3600, // From 1 hour after start
            baseTime + 10800  // To 3 hours after start
        );
        
        assertEq(historical.length, 3);
        
        // Should be sorted by timestamp
        assertTrue(historical[0].timestamp <= historical[1].timestamp);
        assertTrue(historical[1].timestamp <= historical[2].timestamp);
        
        vm.stopPrank();
    }
    
    function testGetRecentData() public {
        // Deploy tracker and add data
        vm.prank(owner);
        address trackerAddr = factory.deployTracker(
            SYMBOL,
            NAME,
            TOKEN_ADDRESS,
            DECIMALS,
            trackerOwner
        );
        tracker = TokenMarketCapTracker(trackerAddr);
        
        // Add data points
        vm.startPrank(owner);
        for (uint256 i = 0; i < 5; i++) {
            tracker.updateMarketData(
                block.timestamp - (i * 3600), // Every hour backwards
                (1000000000 + i * 1000000) * 1e18,
                (50000 + i * 10) * 1e18,
                30000000 * 1e18,
                19500000 * 1e18,
                21000000 * 1e18
            );
        }
        
        // Get recent 3 data points
        TokenMarketCapTracker.MarketData[] memory recent = tracker.getRecentData(3);
        
        assertEq(recent.length, 3);
        
        // Should be sorted by timestamp descending (most recent first)
        assertTrue(recent[0].timestamp >= recent[1].timestamp);
        assertTrue(recent[1].timestamp >= recent[2].timestamp);
        
        vm.stopPrank();
    }
    
    function testBatchDeployTrackers() public {
        string[] memory symbols = new string[](3);
        string[] memory names = new string[](3);
        address[] memory tokenAddresses = new address[](3);
        uint8[] memory decimals = new uint8[](3);
        address[] memory owners = new address[](3);
        
        symbols[0] = "BTC";
        symbols[1] = "ETH";
        symbols[2] = "USDT";
        
        names[0] = "Bitcoin";
        names[1] = "Ethereum";
        names[2] = "Tether USD";
        
        tokenAddresses[0] = address(0x1);
        tokenAddresses[1] = address(0x2);
        tokenAddresses[2] = address(0x3);
        
        decimals[0] = 18;
        decimals[1] = 18;
        decimals[2] = 6;
        
        owners[0] = trackerOwner;
        owners[1] = trackerOwner;
        owners[2] = trackerOwner;
        
        vm.startPrank(owner);
        address[] memory deployedTrackers = factory.batchDeployTrackers(
            symbols,
            names,
            tokenAddresses,
            decimals,
            owners
        );
        
        assertEq(deployedTrackers.length, 3);
        assertEq(factory.getTrackerCount(), 3);
        
        // Verify each tracker
        for (uint256 i = 0; i < 3; i++) {
            address trackerAddr = deployedTrackers[i];
            assertNotEq(trackerAddr, address(0));
            assertTrue(factory.isValidTracker(trackerAddr));
            
            TokenMarketCapTracker t = TokenMarketCapTracker(trackerAddr);
            assertEq(t.tokenSymbol(), symbols[i]);
            assertEq(t.tokenName(), names[i]);
            assertEq(t.tokenAddress(), tokenAddresses[i]);
            assertEq(t.tokenDecimals(), decimals[i]);
        }
        
        vm.stopPrank();
    }
    
    function testBatchUpdateMultipleTokens() public {
        // Deploy multiple trackers first
        vm.startPrank(owner);
        factory.deployTracker("BTC", "Bitcoin", address(0x1), 18, trackerOwner);
        factory.deployTracker("ETH", "Ethereum", address(0x2), 18, trackerOwner);
        
        // Prepare batch update data
        string[] memory symbols = new string[](2);
        uint256[] memory timestamps = new uint256[](2);
        uint256[] memory marketCaps = new uint256[](2);
        uint256[] memory prices = new uint256[](2);
        uint256[] memory volumes24h = new uint256[](2);
        uint256[] memory circulatingSupplies = new uint256[](2);
        uint256[] memory totalSupplies = new uint256[](2);
        
        symbols[0] = "BTC";
        symbols[1] = "ETH";
        
        timestamps[0] = block.timestamp;
        timestamps[1] = block.timestamp;
        
        marketCaps[0] = 1000000000 * 1e18;
        marketCaps[1] = 400000000 * 1e18;
        
        prices[0] = 50000 * 1e18;
        prices[1] = 3000 * 1e18;
        
        volumes24h[0] = 30000000 * 1e18;
        volumes24h[1] = 20000000 * 1e18;
        
        circulatingSupplies[0] = 19500000 * 1e18;
        circulatingSupplies[1] = 120000000 * 1e18;
        
        totalSupplies[0] = 21000000 * 1e18;
        totalSupplies[1] = 120000000 * 1e18;
        
        factory.batchUpdateMultipleTokens(
            symbols,
            timestamps,
            marketCaps,
            prices,
            volumes24h,
            circulatingSupplies,
            totalSupplies
        );
        
        // Verify data was updated
        address btcTracker = factory.getTrackerBySymbol("BTC");
        address ethTracker = factory.getTrackerBySymbol("ETH");
        
        TokenMarketCapTracker.MarketData memory btcData = 
            TokenMarketCapTracker(btcTracker).getMarketData(timestamps[0]);
        TokenMarketCapTracker.MarketData memory ethData = 
            TokenMarketCapTracker(ethTracker).getMarketData(timestamps[1]);
        
        assertEq(btcData.marketCap, marketCaps[0]);
        assertEq(ethData.marketCap, marketCaps[1]);
        assertEq(btcData.price, prices[0]);
        assertEq(ethData.price, prices[1]);
        
        vm.stopPrank();
    }
    
    function testGetMultipleLatestData() public {
        // Deploy and populate multiple trackers
        vm.startPrank(owner);
        factory.deployTracker("BTC", "Bitcoin", address(0x1), 18, trackerOwner);
        factory.deployTracker("ETH", "Ethereum", address(0x2), 18, trackerOwner);
        factory.deployTracker("EMPTY", "Empty Token", address(0x3), 18, trackerOwner);
        
        // Add data to BTC and ETH, leave EMPTY empty
        address btcTracker = factory.getTrackerBySymbol("BTC");
        address ethTracker = factory.getTrackerBySymbol("ETH");
        
        TokenMarketCapTracker(btcTracker).updateMarketData(
            block.timestamp,
            1000000000 * 1e18,
            50000 * 1e18,
            30000000 * 1e18,
            19500000 * 1e18,
            21000000 * 1e18
        );
        
        TokenMarketCapTracker(ethTracker).updateMarketData(
            block.timestamp,
            400000000 * 1e18,
            3000 * 1e18,
            20000000 * 1e18,
            120000000 * 1e18,
            120000000 * 1e18
        );
        
        // Get multiple latest data
        string[] memory symbols = new string[](3);
        symbols[0] = "BTC";
        symbols[1] = "ETH";
        symbols[2] = "EMPTY";
        
        TokenMarketCapTracker.MarketData[] memory latestData = 
            factory.getMultipleLatestData(symbols);
        
        assertEq(latestData.length, 3);
        
        // BTC should have data
        assertEq(latestData[0].marketCap, 1000000000 * 1e18);
        assertEq(latestData[0].price, 50000 * 1e18);
        
        // ETH should have data
        assertEq(latestData[1].marketCap, 400000000 * 1e18);
        assertEq(latestData[1].price, 3000 * 1e18);
        
        // EMPTY should return empty data
        assertEq(latestData[2].timestamp, 0);
        assertEq(latestData[2].marketCap, 0);
        
        vm.stopPrank();
    }
    
    function testGetTrackerInfo() public {
        vm.startPrank(owner);
        factory.deployTracker(SYMBOL, NAME, TOKEN_ADDRESS, DECIMALS, trackerOwner);
        
        (
            address tracker,
            string memory symbol,
            string memory name,
            address tokenAddress,
            uint8 decimals,
            address trackerOwnerAddr,
            uint256 dataCount
        ) = factory.getTrackerInfo(0);
        
        assertEq(symbol, SYMBOL);
        assertEq(name, NAME);
        assertEq(tokenAddress, TOKEN_ADDRESS);
        assertEq(decimals, DECIMALS);
        assertEq(trackerOwnerAddr, trackerOwner);
        assertEq(dataCount, 0);
        
        vm.stopPrank();
    }
    
    function testCleanOldData() public {
        // Deploy tracker
        vm.prank(owner);
        address trackerAddr = factory.deployTracker(
            SYMBOL,
            NAME,
            TOKEN_ADDRESS,
            DECIMALS,
            trackerOwner
        );
        tracker = TokenMarketCapTracker(trackerAddr);
        
        // Add data with different timestamps
        vm.startPrank(trackerOwner);
        uint256 oldTime = block.timestamp - 86400; // 24 hours ago
        uint256 newTime = block.timestamp;
        
        tracker.updateMarketData(oldTime, 1e18, 1e18, 1e18, 1e18, 1e18);
        tracker.updateMarketData(newTime, 2e18, 2e18, 2e18, 2e18, 2e18);
        
        assertEq(tracker.getDataCount(), 2);
        
        // Clean data older than 12 hours
        uint256 cutoffTime = block.timestamp - 43200;
        tracker.cleanOldData(cutoffTime);
        
        // Should only have 1 data point left
        assertEq(tracker.getDataCount(), 1);
        
        // Old timestamp should not exist
        assertFalse(tracker.timestampExists(oldTime));
        assertTrue(tracker.timestampExists(newTime));
        
        vm.stopPrank();
    }
    
    function testGetTrackersWithPagination() public {
        // Deploy multiple trackers
        vm.startPrank(owner);
        for (uint256 i = 0; i < 5; i++) {
            factory.deployTracker(
                string(abi.encodePacked("TOKEN", vm.toString(i))),
                string(abi.encodePacked("Token ", vm.toString(i))),
                address(uint160(i + 1)),
                18,
                trackerOwner
            );
        }
        
        // Test pagination
        address[] memory page1 = factory.getTrackers(0, 3);
        assertEq(page1.length, 3);
        
        address[] memory page2 = factory.getTrackers(3, 3);
        assertEq(page2.length, 2); // Only 2 left
        
        // Test out of bounds
        vm.expectRevert("Offset out of bounds");
        factory.getTrackers(10, 1);
        
        vm.stopPrank();
    }
    
    function testRemoveTracker() public {
        // Deploy tracker
        vm.startPrank(owner);
        factory.deployTracker(SYMBOL, NAME, TOKEN_ADDRESS, DECIMALS, trackerOwner);
        
        assertEq(factory.getTrackerCount(), 1);
        assertTrue(factory.symbolExists(SYMBOL));
        assertNotEq(factory.getTrackerBySymbol(SYMBOL), address(0));
        
        // Remove tracker
        factory.removeTracker(SYMBOL);
        
        assertEq(factory.getTrackerCount(), 0);
        assertFalse(factory.symbolExists(SYMBOL));
        assertEq(factory.getTrackerBySymbol(SYMBOL), address(0));
        
        vm.stopPrank();
    }
    
    function testTransferTrackerOwnership() public {
        // Deploy tracker
        vm.startPrank(owner);
        address trackerAddr = factory.deployTracker(
            SYMBOL,
            NAME,
            TOKEN_ADDRESS,
            DECIMALS,
            trackerOwner
        );
        
        address newOwner = address(0x99);
        
        // Transfer ownership through factory
        factory.transferTrackerOwnership(trackerAddr, newOwner);
        
        // Verify ownership transferred
        tracker = TokenMarketCapTracker(trackerAddr);
        assertEq(tracker.owner(), newOwner);
        
        vm.stopPrank();
    }
}