# Design Document

## Overview

This design document outlines the architecture and implementation approach for converting the ProjectX DAO web application into a comprehensive Flutter mobile application. The Flutter app will maintain all existing functionality while providing a native mobile experience optimized for iOS and Android platforms.

## Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Flutter Application                      │
├─────────────────────────────────────────────────────────────┤
│  Presentation Layer (UI Widgets)                           │
│  ├── Dashboard Screen        ├── Treasury Screen           │
│  ├── Proposals Screen        ├── Members Screen            │
│  ├── Wallet Connection       ├── Settings Screen           │
│  └── Common Widgets (Cards, Modals, Forms)                 │
├─────────────────────────────────────────────────────────────┤
│  Business Logic Layer (BLoC/State Management)              │
│  ├── Dashboard BLoC          ├── Treasury BLoC             │
│  ├── Proposals BLoC          ├── Members BLoC              │
│  ├── Wallet BLoC             ├── WebSocket BLoC            │
│  └── Navigation BLoC                                       │
├─────────────────────────────────────────────────────────────┤
│  Data Layer (Services & Repositories)                      │
│  ├── DAO API Service         ├── Wallet Service            │
│  ├── WebSocket Service       ├── Storage Service           │
│  ├── Crypto Service          ├── Notification Service      │
│  └── Cache Service                                         │
├─────────────────────────────────────────────────────────────┤
│  Platform Layer                                            │
│  ├── HTTP Client             ├── Secure Storage            │
│  ├── WebSocket Client        ├── Local Database            │
│  ├── Crypto Libraries        ├── Push Notifications        │
│  └── Platform Channels                                     │
└─────────────────────────────────────────────────────────────┘
```

### State Management Architecture

The application will use the BLoC (Business Logic Component) pattern for state management, providing:

- **Separation of Concerns**: UI widgets only handle presentation
- **Testability**: Business logic is isolated and easily testable
- **Reactive Programming**: Stream-based state updates
- **Scalability**: Easy to add new features and maintain existing ones

## Components and Interfaces

### 1. Core Models

#### User Model
```dart
class User {
  final String address;
  final String? publicKey;
  final double balance;
  final double reputation;
  final DateTime lastActivity;
  final bool isConnected;
  
  // Serialization methods
  Map<String, dynamic> toJson();
  factory User.fromJson(Map<String, dynamic> json);
}
```

#### Proposal Model
```dart
class Proposal {
  final String id;
  final String title;
  final String description;
  final String creator;
  final ProposalType type;
  final ProposalStatus status;
  final VotingType votingType;
  final DateTime startTime;
  final DateTime endTime;
  final int threshold;
  final VotingResults? results;
  final String? metadataHash;
  
  // Serialization and utility methods
}

enum ProposalType { general, treasury, technical, parameter }
enum ProposalStatus { pending, active, passed, rejected, executed, cancelled }
enum VotingType { simple, quadratic, weighted, reputation }
```

#### Vote Model
```dart
class Vote {
  final String proposalId;
  final String voter;
  final VoteChoice choice;
  final int weight;
  final String? reason;
  final DateTime timestamp;
  final String signature;
}

enum VoteChoice { yes, no, abstain }
```

#### Treasury Models
```dart
class Treasury {
  final double balance;
  final int requiredSignatures;
  final List<String> signers;
  final List<TreasuryTransaction> pendingTransactions;
}

class TreasuryTransaction {
  final String id;
  final String recipient;
  final double amount;
  final String purpose;
  final bool executed;
  final List<String> signatures;
  final DateTime createdAt;
}
```

### 2. Service Layer

#### DAO API Service
```dart
class DaoApiService {
  final Dio _dio;
  final String baseUrl;
  
  // Proposal methods
  Future<List<Proposal>> getProposals();
  Future<Proposal> getProposal(String id);
  Future<String> createProposal(CreateProposalRequest request);
  Future<void> castVote(CastVoteRequest request);
  
  // Treasury methods
  Future<Treasury> getTreasury();
  Future<List<TreasuryTransaction>> getTreasuryTransactions();
  Future<String> createTreasuryTransaction(CreateTreasuryTxRequest request);
  
  // Member methods
  Future<List<User>> getMembers();
  Future<User> getMember(String address);
  
  // Token methods
  Future<double> getTokenBalance(String address);
  Future<void> transferTokens(TransferRequest request);
}
```

#### Wallet Service
```dart
class WalletService {
  // Connection methods
  Future<WalletConnection> connectWallet(WalletType type);
  Future<void> disconnectWallet();
  Future<bool> isWalletConnected();
  
  // Transaction signing
  Future<SignedTransaction> signTransaction(TransactionData data);
  Future<String> signMessage(String message);
  
  // Wallet info
  Future<WalletInfo> getWalletInfo();
  Future<double> getBalance();
  
  // Storage
  Future<void> storeWalletCredentials(WalletCredentials credentials);
  Future<WalletCredentials?> getStoredCredentials();
  Future<void> clearStoredCredentials();
}

enum WalletType { metamask, walletConnect, manual, ledger }
```

#### WebSocket Service
```dart
class WebSocketService {
  Stream<WebSocketEvent> get eventStream;
  
  Future<void> connect();
  Future<void> disconnect();
  void subscribeToEvents(List<String> eventTypes);
  void unsubscribeFromEvents(List<String> eventTypes);
  
  // Connection status
  bool get isConnected;
  Stream<bool> get connectionStatus;
}
```

### 3. BLoC Components

#### Dashboard BLoC
```dart
class DashboardBloc extends Bloc<DashboardEvent, DashboardState> {
  final DaoApiService _daoApiService;
  final WebSocketService _webSocketService;
  
  // Events: LoadDashboard, RefreshDashboard, UpdateStats
  // States: DashboardLoading, DashboardLoaded, DashboardError
}
```

#### Proposals BLoC
```dart
class ProposalsBloc extends Bloc<ProposalsEvent, ProposalsState> {
  final DaoApiService _daoApiService;
  final WalletService _walletService;
  
  // Events: LoadProposals, CreateProposal, CastVote, FilterProposals
  // States: ProposalsLoading, ProposalsLoaded, ProposalCreated, VoteCast
}
```

#### Wallet BLoC
```dart
class WalletBloc extends Bloc<WalletEvent, WalletState> {
  final WalletService _walletService;
  
  // Events: ConnectWallet, DisconnectWallet, UpdateBalance
  // States: WalletDisconnected, WalletConnecting, WalletConnected
}
```

### 4. UI Components

#### Screen Structure
```dart
// Main navigation structure
class MainScreen extends StatelessWidget {
  // Bottom navigation with Dashboard, Proposals, Treasury, Members
}

// Individual screens
class DashboardScreen extends StatelessWidget {
  // Stats cards, recent activity, quick actions
}

class ProposalsScreen extends StatelessWidget {
  // Proposal list, filters, create proposal FAB
}

class TreasuryScreen extends StatelessWidget {
  // Treasury overview, transaction history, create transaction
}

class MembersScreen extends StatelessWidget {
  // Member grid/list, search functionality
}
```

#### Reusable Widgets
```dart
class ProposalCard extends StatelessWidget {
  // Displays proposal information with voting interface
}

class StatCard extends StatelessWidget {
  // Dashboard statistics display
}

class WalletConnectionDialog extends StatelessWidget {
  // Wallet connection options and forms
}

class VotingModal extends StatelessWidget {
  // Vote casting interface
}
```

## Data Models

### Local Storage Schema

#### Hive Boxes (Local Database)
```dart
// User preferences and settings
@HiveType(typeId: 0)
class AppSettings {
  @HiveField(0) String? lastConnectedWallet;
  @HiveField(1) bool enableNotifications;
  @HiveField(2) String? preferredLanguage;
  @HiveField(3) bool darkMode;
}

// Cached proposals for offline access
@HiveType(typeId: 1)
class CachedProposal {
  @HiveField(0) String id;
  @HiveField(1) String title;
  @HiveField(2) String description;
  @HiveField(3) DateTime cachedAt;
  // ... other fields
}

// Cached user data
@HiveType(typeId: 2)
class CachedUser {
  @HiveField(0) String address;
  @HiveField(1) double balance;
  @HiveField(2) DateTime lastUpdated;
}
```

#### Secure Storage (Flutter Secure Storage)
```dart
// Sensitive data storage
class SecureStorageKeys {
  static const String privateKey = 'wallet_private_key';
  static const String walletAddress = 'wallet_address';
  static const String walletType = 'wallet_type';
  static const String apiToken = 'api_token';
}
```

### API Request/Response Models

#### Request Models
```dart
class CreateProposalRequest {
  final String title;
  final String description;
  final ProposalType proposalType;
  final VotingType votingType;
  final int duration;
  final int threshold;
  final String metadataHash;
  final String privateKey;
}

class CastVoteRequest {
  final String proposalId;
  final VoteChoice choice;
  final int weight;
  final String? reason;
  final String privateKey;
}
```

#### Response Models
```dart
class ApiResponse<T> {
  final bool success;
  final T? data;
  final String? error;
  final int? statusCode;
}

class PaginatedResponse<T> {
  final List<T> items;
  final int totalCount;
  final int page;
  final int pageSize;
  final bool hasMore;
}
```

## Error Handling

### Error Types and Handling Strategy

#### Network Errors
```dart
class NetworkException implements Exception {
  final String message;
  final int? statusCode;
  final String? endpoint;
  
  NetworkException(this.message, {this.statusCode, this.endpoint});
}

// Retry mechanism with exponential backoff
class RetryPolicy {
  final int maxRetries;
  final Duration initialDelay;
  final double backoffMultiplier;
  
  Future<T> execute<T>(Future<T> Function() operation);
}
```

#### Wallet Errors
```dart
class WalletException implements Exception {
  final WalletErrorType type;
  final String message;
  final String? details;
  
  WalletException(this.type, this.message, {this.details});
}

enum WalletErrorType {
  notInstalled,
  connectionFailed,
  userRejected,
  invalidCredentials,
  signingFailed,
  networkMismatch
}
```

#### Error Recovery Strategies
- **Network Errors**: Automatic retry with exponential backoff
- **Wallet Errors**: User-friendly error messages with recovery suggestions
- **Validation Errors**: Real-time form validation with clear feedback
- **Server Errors**: Graceful degradation with cached data when available

## Testing Strategy

### Unit Testing
```dart
// Service layer testing
class DaoApiServiceTest {
  late DaoApiService service;
  late MockDio mockDio;
  
  @Test
  void testGetProposals_Success();
  
  @Test
  void testGetProposals_NetworkError();
  
  @Test
  void testCreateProposal_InvalidData();
}

// BLoC testing
class ProposalsBlocTest {
  late ProposalsBloc bloc;
  late MockDaoApiService mockApiService;
  
  @Test
  void testLoadProposals_EmitsLoadedState();
  
  @Test
  void testCreateProposal_EmitsCreatedState();
}
```

### Widget Testing
```dart
class ProposalCardTest {
  @Test
  void testProposalCard_DisplaysCorrectData();
  
  @Test
  void testProposalCard_VoteButtonTap();
  
  @Test
  void testProposalCard_StatusIndicator();
}
```

### Integration Testing
```dart
class AppIntegrationTest {
  @Test
  void testCompleteProposalFlow();
  
  @Test
  void testWalletConnectionFlow();
  
  @Test
  void testOfflineMode();
}
```

### Test Coverage Goals
- **Unit Tests**: 90%+ coverage for business logic
- **Widget Tests**: 80%+ coverage for UI components
- **Integration Tests**: Cover all critical user flows

## Platform-Specific Considerations

### iOS Specific
- **Cupertino Design**: Use CupertinoPageScaffold for iOS-style navigation
- **iOS Keychain**: Leverage iOS Keychain for secure storage
- **App Store Guidelines**: Ensure compliance with App Store review guidelines
- **Push Notifications**: APNs integration for real-time updates

### Android Specific
- **Material Design**: Follow Material Design 3 guidelines
- **Android Keystore**: Use Android Keystore for secure key management
- **Background Processing**: Handle background tasks appropriately
- **Play Store**: Ensure compliance with Play Store policies

### Cross-Platform Optimizations
- **Responsive Design**: Adapt to different screen sizes and orientations
- **Performance**: Optimize for both platforms with platform-specific code where needed
- **Accessibility**: Implement accessibility features for both platforms
- **Internationalization**: Support multiple languages and locales

## Security Considerations

### Cryptographic Security
- **Key Management**: Use platform-specific secure storage for private keys
- **Transaction Signing**: Implement proper ECDSA signing for transactions
- **Data Encryption**: Encrypt sensitive data at rest and in transit
- **Certificate Pinning**: Pin SSL certificates for API communications

### Application Security
- **Code Obfuscation**: Obfuscate release builds to prevent reverse engineering
- **Root/Jailbreak Detection**: Detect compromised devices and warn users
- **Biometric Authentication**: Optional biometric authentication for sensitive operations
- **Session Management**: Implement secure session handling with automatic timeouts

### Network Security
- **HTTPS Only**: All API communications over HTTPS
- **Request Signing**: Sign API requests to prevent tampering
- **Rate Limiting**: Implement client-side rate limiting to prevent abuse
- **Input Validation**: Validate all user inputs before processing

## Performance Optimizations

### Memory Management
- **Lazy Loading**: Load data on-demand to reduce memory usage
- **Image Caching**: Implement efficient image caching for avatars and icons
- **Widget Recycling**: Use ListView.builder for large lists
- **Memory Profiling**: Regular memory profiling to identify leaks

### Network Optimization
- **Request Batching**: Batch multiple API requests where possible
- **Caching Strategy**: Implement multi-level caching (memory, disk, network)
- **Compression**: Use gzip compression for API responses
- **Connection Pooling**: Reuse HTTP connections for better performance

### UI Performance
- **Widget Optimization**: Use const constructors and avoid unnecessary rebuilds
- **Animation Performance**: Use efficient animations with proper disposal
- **List Performance**: Implement virtual scrolling for large datasets
- **State Management**: Optimize BLoC state updates to minimize rebuilds

## Deployment Strategy

### Build Configuration
```yaml
# pubspec.yaml dependencies
dependencies:
  flutter:
    sdk: flutter
  bloc: ^8.1.0
  flutter_bloc: ^8.1.0
  dio: ^5.0.0
  hive: ^2.2.3
  hive_flutter: ^1.1.0
  flutter_secure_storage: ^9.0.0
  web_socket_channel: ^2.4.0
  crypto: ^3.0.3
  connectivity_plus: ^4.0.0
  permission_handler: ^10.4.0
  local_auth: ^2.1.0
  
dev_dependencies:
  flutter_test:
    sdk: flutter
  bloc_test: ^9.1.0
  mockito: ^5.4.0
  integration_test:
    sdk: flutter
```

### Build Variants
- **Development**: Debug build with logging and development tools
- **Staging**: Release build pointing to staging environment
- **Production**: Optimized release build for app stores

### CI/CD Pipeline
1. **Code Quality**: Linting, formatting, and static analysis
2. **Testing**: Run all unit, widget, and integration tests
3. **Build**: Create platform-specific builds (APK, IPA)
4. **Security Scan**: Scan for security vulnerabilities
5. **Deployment**: Deploy to app stores or internal distribution

This design provides a comprehensive foundation for converting the web application to Flutter while maintaining all functionality and ensuring optimal mobile performance.