// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "@openzeppelin/contracts-upgradeable/access/OwnableUpgradeable.sol";
import "@openzeppelin/contracts-upgradeable/security/ReentrancyGuardUpgradeable.sol";
import "@openzeppelin/contracts/proxy/Clones.sol";
import "@openzeppelin/contracts-upgradeable/proxy/utils/UUPSUpgradeable.sol";


/**
 * @title TokenMarketCapTracker
 * @dev Contract để lưu trữ market cap data cho một token cụ thể
 */
contract TokenMarketCapTracker is Initializable, OwnableUpgradeable, ReentrancyGuardUpgradeable {
    
    struct MarketData {
        uint256 timestamp;
        uint256 marketCap;      // Market cap in USD (wei format)
        uint256 price;          // Price in USD with 18 decimal places
        uint256 volume24h;      // 24h volume in USD
        uint256 circulatingSupply; // Circulating supply
        uint256 totalSupply;    // Total supply
    }
    
    // Token information
    string public tokenSymbol;
    string public tokenName;
    address public tokenAddress;
    uint8 public tokenDecimals;
    
    // Data storage
    mapping(uint256 => MarketData) public marketData;
    uint256[] public timestamps;
    mapping(uint256 => bool) public timestampExists;
    
    // Factory contract that deployed this tracker
    address public factory;
    uint256[45] private __gap;

    // Events
    event MarketDataUpdated(
        uint256 indexed timestamp,
        uint256 marketCap,
        uint256 price,
        uint256 volume24h,
        uint256 circulatingSupply
    );
    
    event BatchDataUpdated(uint256 count);
    event TokenInfoUpdated(string symbol, string name, address tokenAddress);
    
    // Modifiers
    modifier onlyFactoryOrOwner() {
        require(msg.sender == owner() || msg.sender == factory, "Not authorized");
        _;
    }
    
    modifier validTimestamp(uint256 _timestamp) {
        require(_timestamp > 0, "Invalid timestamp");
        require(_timestamp <= block.timestamp, "Future timestamp not allowed");
        _;
    }
    /**
     * @dev Initialize the tracker (used by factory)
     */
    function initialize(
        string memory _symbol,
        string memory _name,
        address _tokenAddress,
        uint8 _decimals,
        address _owner,
        address _factory
    ) external {
        __Ownable_init(_owner);
        __ReentrancyGuard_init();
        require(bytes(tokenSymbol).length == 0, "Already initialized");
        
        tokenSymbol = _symbol;
        tokenName = _name;
        tokenAddress = _tokenAddress;
        tokenDecimals = _decimals;
        factory = _factory;
        
        _transferOwnership(_owner);
        
        emit TokenInfoUpdated(_symbol, _name, _tokenAddress);
    }
    
    /**
     * @dev Update market data for the token
     */
    function updateMarketData(
        uint256 _timestamp,
        uint256 _marketCap,
        uint256 _price,
        uint256 _volume24h,
        uint256 _circulatingSupply,
        uint256 _totalSupply
    ) external onlyFactoryOrOwner validTimestamp(_timestamp) {
        
        if (!timestampExists[_timestamp]) {
            timestamps.push(_timestamp);
            timestampExists[_timestamp] = true;
        }
        
        marketData[_timestamp] = MarketData({
            timestamp: _timestamp,
            marketCap: _marketCap,
            price: _price,
            volume24h: _volume24h,
            circulatingSupply: _circulatingSupply,
            totalSupply: _totalSupply
        });
        
        emit MarketDataUpdated(_timestamp, _marketCap, _price, _volume24h, _circulatingSupply);
    }
    
    /**
     * @dev Batch update market data
     */
    function batchUpdateMarketData(
        uint256[] calldata _timestamps,
        uint256[] calldata _marketCaps,
        uint256[] calldata _prices,
        uint256[] calldata _volumes24h,
        uint256[] calldata _circulatingSupplies,
        uint256[] calldata _totalSupplies
    ) external onlyFactoryOrOwner nonReentrant {
        require(
            _timestamps.length == _marketCaps.length &&
            _marketCaps.length == _prices.length &&
            _prices.length == _volumes24h.length &&
            _volumes24h.length == _circulatingSupplies.length &&
            _circulatingSupplies.length == _totalSupplies.length,
            "Array lengths must match"
        );
        
        require(_timestamps.length <= 100, "Batch size too large");
        
        for (uint256 i = 0; i < _timestamps.length; i++) {
            require(_timestamps[i] > 0, "Invalid timestamp");
            require(_timestamps[i] <= block.timestamp, "Future timestamp not allowed");
            
            if (!timestampExists[_timestamps[i]]) {
                timestamps.push(_timestamps[i]);
                timestampExists[_timestamps[i]] = true;
            }
            
            marketData[_timestamps[i]] = MarketData({
                timestamp: _timestamps[i],
                marketCap: _marketCaps[i],
                price: _prices[i],
                volume24h: _volumes24h[i],
                circulatingSupply: _circulatingSupplies[i],
                totalSupply: _totalSupplies[i]
            });
            
            emit MarketDataUpdated(_timestamps[i], _marketCaps[i], _prices[i], _volumes24h[i], _circulatingSupplies[i]);
        }
        
        emit BatchDataUpdated(_timestamps.length);
    }
    
    /**
     * @dev Get market data at specific timestamp
     */
    function getMarketData(uint256 _timestamp) 
        external 
        view 
        returns (MarketData memory) 
    {
        return marketData[_timestamp];
    }
    
    /**
     * @dev Get latest market data
     */
    function getLatestData() 
        external 
        view 
        returns (MarketData memory) 
    {
        require(timestamps.length > 0, "No data available");
        
        uint256 latestTimestamp = 0;
        for (uint256 i = 0; i < timestamps.length; i++) {
            if (timestamps[i] > latestTimestamp) {
                latestTimestamp = timestamps[i];
            }
        }
        
        return marketData[latestTimestamp];
    }
    
    /**
     * @dev Get historical data in time range
     */
    function getHistoricalData(uint256 _fromTimestamp, uint256 _toTimestamp) 
        external 
        view 
        returns (MarketData[] memory) 
    {
        require(_fromTimestamp <= _toTimestamp, "Invalid time range");
        
        uint256 count = 0;
        for (uint256 i = 0; i < timestamps.length; i++) {
            if (timestamps[i] >= _fromTimestamp && timestamps[i] <= _toTimestamp) {
                count++;
            }
        }
        
        MarketData[] memory result = new MarketData[](count);
        uint256 index = 0;
        
        for (uint256 i = 0; i < timestamps.length; i++) {
            if (timestamps[i] >= _fromTimestamp && timestamps[i] <= _toTimestamp) {
                result[index] = marketData[timestamps[i]];
                index++;
            }
        }
        
        // Sort by timestamp
        for (uint256 i = 0; i < result.length - 1; i++) {
            for (uint256 j = 0; j < result.length - i - 1; j++) {
                if (result[j].timestamp > result[j + 1].timestamp) {
                    MarketData memory temp = result[j];
                    result[j] = result[j + 1];
                    result[j + 1] = temp;
                }
            }
        }
        
        return result;
    }
    
    /**
     * @dev Get recent N data points
     */
    function getRecentData(uint256 _count) 
        external 
        view 
        returns (MarketData[] memory) 
    {
        require(_count > 0, "Count must be greater than 0");
        require(timestamps.length > 0, "No data available");
        
        uint256 actualCount = _count;
        if (actualCount > timestamps.length) {
            actualCount = timestamps.length;
        }
        
        uint256[] memory sortedTimestamps = new uint256[](timestamps.length);
        for (uint256 i = 0; i < timestamps.length; i++) {
            sortedTimestamps[i] = timestamps[i];
        }
        
        // Sort descending
        for (uint256 i = 0; i < sortedTimestamps.length - 1; i++) {
            for (uint256 j = 0; j < sortedTimestamps.length - i - 1; j++) {
                if (sortedTimestamps[j] < sortedTimestamps[j + 1]) {
                    uint256 temp = sortedTimestamps[j];
                    sortedTimestamps[j] = sortedTimestamps[j + 1];
                    sortedTimestamps[j + 1] = temp;
                }
            }
        }
        
        MarketData[] memory result = new MarketData[](actualCount);
        for (uint256 i = 0; i < actualCount; i++) {
            result[i] = marketData[sortedTimestamps[i]];
        }
        
        return result;
    }
    
    /**
     * @dev Get data count
     */
    function getDataCount() external view returns (uint256) {
        return timestamps.length;
    }
    
    /**
     * @dev Get token information
     */
    function getTokenInfo() 
        external 
        view 
        returns (
            string memory symbol,
            string memory name,
            address tokenAddr,
            uint8 decimals
        ) 
    {
        return (tokenSymbol, tokenName, tokenAddress, tokenDecimals);
    }
    
    /**
     * @dev Clean old data before timestamp
     */
    function cleanOldData(uint256 _beforeTimestamp) external onlyOwner {
        uint256[] memory newTimestamps = new uint256[](timestamps.length);
        uint256 newCount = 0;
        
        for (uint256 i = 0; i < timestamps.length; i++) {
            if (timestamps[i] >= _beforeTimestamp) {
                newTimestamps[newCount] = timestamps[i];
                newCount++;
            } else {
                delete marketData[timestamps[i]];
                delete timestampExists[timestamps[i]];
            }
        }
        
        delete timestamps;
        for (uint256 i = 0; i < newCount; i++) {
            timestamps.push(newTimestamps[i]);
        }
    }
}

/**
 * @title TokenMarketCapFactory
 * @dev Factory contract để tạo và quản lý các TokenMarketCapTracker
 */
contract TokenMarketCapFactory is Initializable, OwnableUpgradeable, ReentrancyGuardUpgradeable {
    
    // Template contract for cloning
    address public  trackerTemplate;
    
    // Mapping từ token symbol/address đến tracker contract
    mapping(string => address) public symbolToTracker;
    mapping(address => address) public tokenAddressToTracker;
    
    // List of all deployed trackers
    address[] public allTrackers;
    mapping(address => bool) public isValidTracker;
    
    // Mapping để check xem symbol đã tồn tại chưa
    mapping(string => bool) public symbolExists;
    uint256[45] private __gap;

    // Events
    event TrackerDeployed(
        string indexed symbol,
        string name,
        address indexed tokenAddress,
        address indexed tracker,
        address owner
    );
    
    event TrackerOwnershipTransferred(
        address indexed tracker,
        address indexed previousOwner,
        address indexed newOwner
    );
    
    // constructor() {
    //     // Deploy template contract
    //     trackerTemplate = address(new TokenMarketCapTracker());
    // }
    function initialize(
    ) external {
        __Ownable_init(msg.sender);
        __ReentrancyGuard_init();
        trackerTemplate = address(new TokenMarketCapTracker());
    }

    /**
     * @dev Deploy new tracker for a token
     */
    function deployTracker(
        string memory _symbol,
        string memory _name,
        address _tokenAddress,
        uint8 _decimals,
        address _trackerOwner
    ) public onlyOwner returns (address) {
        require(bytes(_symbol).length > 0, "Empty symbol");
        require(bytes(_name).length > 0, "Empty name");
        require(!symbolExists[_symbol], "Symbol already exists");
        require(_trackerOwner != address(0), "Invalid owner");
        
        // Clone template contract
        address tracker = Clones.clone(trackerTemplate);
        
        // Initialize tracker
        TokenMarketCapTracker(tracker).initialize(
            _symbol,
            _name,
            _tokenAddress,
            _decimals,
            _trackerOwner,
            address(this)
        );
        
        // Update mappings
        symbolToTracker[_symbol] = tracker;
        if (_tokenAddress != address(0)) {
            tokenAddressToTracker[_tokenAddress] = tracker;
        }
        
        allTrackers.push(tracker);
        isValidTracker[tracker] = true;
        symbolExists[_symbol] = true;
        
        emit TrackerDeployed(_symbol, _name, _tokenAddress, tracker, _trackerOwner);
        
        return tracker;
    }
    
    /**
     * @dev Batch deploy trackers
     */
    function batchDeployTrackers(
        string[] memory _symbols,
        string[] memory _names,
        address[] memory _tokenAddresses,
        uint8[] memory _decimals,
        address[] memory _trackerOwners
    ) external onlyOwner nonReentrant returns (address[] memory) {
        require(
            _symbols.length == _names.length &&
            _names.length == _tokenAddresses.length &&
            _tokenAddresses.length == _decimals.length &&
            _decimals.length == _trackerOwners.length,
            "Array lengths must match"
        );
        
        require(_symbols.length <= 50, "Too many trackers to deploy");
        
        address[] memory newTrackers = new address[](_symbols.length);
        
        for (uint256 i = 0; i < _symbols.length; i++) {
            newTrackers[i] = deployTracker(
                _symbols[i],
                _names[i],
                _tokenAddresses[i],
                _decimals[i],
                _trackerOwners[i]
            );
        }
        
        return newTrackers;
    }
    
    /**
     * @dev Get tracker by symbol
     */
    function getTrackerBySymbol(string memory _symbol) 
        external 
        view 
        returns (address) 
    {
        return symbolToTracker[_symbol];
    }
    
    /**
     * @dev Get tracker by token address
     */
    function getTrackerByTokenAddress(address _tokenAddress) 
        external 
        view 
        returns (address) 
    {
        return tokenAddressToTracker[_tokenAddress];
    }
    
    /**
     * @dev Get all trackers
     */
    function getAllTrackers() external view returns (address[] memory) {
        return allTrackers;
    }
    
    /**
     * @dev Get tracker count
     */
    function getTrackerCount() external view returns (uint256) {
        return allTrackers.length;
    }
    
    /**
     * @dev Get trackers with pagination
     */
    function getTrackers(uint256 _offset, uint256 _limit) 
        external 
        view 
        returns (address[] memory) 
    {
        require(_offset < allTrackers.length, "Offset out of bounds");
        
        uint256 actualLimit = _limit;
        if (_offset + _limit > allTrackers.length) {
            actualLimit = allTrackers.length - _offset;
        }
        
        address[] memory result = new address[](actualLimit);
        for (uint256 i = 0; i < actualLimit; i++) {
            result[i] = allTrackers[_offset + i];
        }
        
        return result;
    }
    
    /**
     * @dev Get tracker info by index
     */
    function getTrackerInfo(uint256 _index) 
        external 
        view 
        returns (
            address tracker,
            string memory symbol,
            string memory name,
            address tokenAddress,
            uint8 decimals,
            address owner,
            uint256 dataCount
        ) 
    {
        require(_index < allTrackers.length, "Index out of bounds");
        
        tracker = allTrackers[_index];
        TokenMarketCapTracker trackerContract = TokenMarketCapTracker(tracker);
        
        (symbol, name, tokenAddress, decimals) = trackerContract.getTokenInfo();
        owner = trackerContract.owner();
        dataCount = trackerContract.getDataCount();
    }
    
    /**
     * @dev Batch update market data for multiple tokens
     */
    function batchUpdateMultipleTokens(
        string[] memory _symbols,
        uint256[] memory _timestamps,
        uint256[] memory _marketCaps,
        uint256[] memory _prices,
        uint256[] memory _volumes24h,
        uint256[] memory _circulatingSupplies,
        uint256[] memory _totalSupplies
    ) external onlyOwner nonReentrant {
        require(
            _symbols.length == _timestamps.length &&
            _timestamps.length == _marketCaps.length &&
            _marketCaps.length == _prices.length &&
            _prices.length == _volumes24h.length &&
            _volumes24h.length == _circulatingSupplies.length &&
            _circulatingSupplies.length == _totalSupplies.length,
            "Array lengths must match"
        );
        
        for (uint256 i = 0; i < _symbols.length; i++) {
            address tracker = symbolToTracker[_symbols[i]];
            require(tracker != address(0), "Tracker not found");
            
            TokenMarketCapTracker(tracker).updateMarketData(
                _timestamps[i],
                _marketCaps[i],
                _prices[i],
                _volumes24h[i],
                _circulatingSupplies[i],
                _totalSupplies[i]
            );
        }
    }
    
    /**
     * @dev Get market data for multiple tokens
     */
    function getMultipleLatestData(string[] memory _symbols) 
        external 
        view 
        returns (TokenMarketCapTracker.MarketData[] memory) 
    {
        TokenMarketCapTracker.MarketData[] memory results = 
            new TokenMarketCapTracker.MarketData[](_symbols.length);
        
        for (uint256 i = 0; i < _symbols.length; i++) {
            address tracker = symbolToTracker[_symbols[i]];
            if (tracker != address(0)) {
                try TokenMarketCapTracker(tracker).getLatestData() returns (
                    TokenMarketCapTracker.MarketData memory data
                ) {
                    results[i] = data;
                } catch {
                    // Return empty data if no data available
                    results[i] = TokenMarketCapTracker.MarketData({
                        timestamp: 0,
                        marketCap: 0,
                        price: 0,
                        volume24h: 0,
                        circulatingSupply: 0,
                        totalSupply: 0
                    });
                }
            }
        }
        
        return results;
    }
    
    /**
     * @dev Emergency function to transfer tracker ownership
     */
    function transferTrackerOwnership(address _tracker, address _newOwner) 
        external onlyOwner 
    {
        require(isValidTracker[_tracker], "Invalid tracker");
        require(_newOwner != address(0), "Invalid new owner");
        
        address previousOwner = TokenMarketCapTracker(_tracker).owner();
        TokenMarketCapTracker(_tracker).transferOwnership(_newOwner);
        
        emit TrackerOwnershipTransferred(_tracker, previousOwner, _newOwner);
    }
    
    /**
     * @dev Remove tracker (emergency function)
     */
    function removeTracker(string memory _symbol) external onlyOwner {
        address tracker = symbolToTracker[_symbol];
        require(tracker != address(0), "Tracker not found");
        
        // Get token address for cleanup
        (,, address tokenAddress,) = TokenMarketCapTracker(tracker).getTokenInfo();
        
        // Clean up mappings
        delete symbolToTracker[_symbol];
        if (tokenAddress != address(0)) {
            delete tokenAddressToTracker[tokenAddress];
        }
        delete isValidTracker[tracker];
        delete symbolExists[_symbol];
        
        // Remove from array (expensive operation, use carefully)
        for (uint256 i = 0; i < allTrackers.length; i++) {
            if (allTrackers[i] == tracker) {
                allTrackers[i] = allTrackers[allTrackers.length - 1];
                allTrackers.pop();
                break;
            }
        }
    }
}