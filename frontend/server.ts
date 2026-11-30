import * as rpc from "vlens/rpc"

export interface CreateAccountRequest {
    name: string
    email: string
    password: string
    confirmPassword: string
}

export interface CreateAccountResponse {
    success: boolean
    error: string
    token: string
    auth: AuthResponse
}

export interface Empty {
}

export interface AuthResponse {
    id: number
    name: string
    email: string
    isAdmin: boolean
}

export interface AdminContextResponse {
    success: boolean
    error: string
    auth: AuthResponse
}

export interface PerformanceInfoResponse {
    success: boolean
    error: string
    slowRequestThresholdMs: number
    totalRequests: number
    slowRequests: number
    errorRequests: number
    averageMs: number
    maxMs: number
    endpoints: PerformanceEndpointSummary[]
    recentSlowRequests: PerformanceRequestSample[]
}

export interface GetRegisteredUsersResponse {
    success: boolean
    error: string
    users: AdminUserSummary[]
    totalUsers: number
    newUsersLast30Days: number
    activeLast7Days: number
    linkedAccounts: number
    totalGames: number
}

export interface SetChessUsernameRequest {
    chesscomUsername: string
}

export interface SetChessUsernameResponse {
    success: boolean
    error: string
}

export interface ChessAccountRequest {
    chesscomUsername: string
}

export interface ChessAccountResponse {
    success: boolean
    error: string
    chesscomUsername: string
}

export interface GetFollowedChessAccountsResponse {
    accounts: FollowedChessAccountResponse[]
}

export interface GetChessProfileResponse {
    chesscomUsername: string
    gameCount: number
    lastSyncedAt: number
    syncing: boolean
}

export interface SyncGamesResponse {
    success: boolean
    error: string
    newGamesAdded: number
    totalGames: number
}

export interface GameFilter {
    timeClass: string
    minOpponentRating: number
    maxOpponentRating: number
    since: number
    until: number
}

export interface CheckpointWindow {
    endTime: number
    games: number
    records: BinaryPositionRecord[]
}

export interface PositionTrend {
    timeControl: string
    windows: CheckpointWindow[]
    lossesWithPosition: number
    lossesWithoutPosition: number
    medianFirstLoss: number
}

export interface GetGameStatsResponse {
    positionTrends: PositionTrend[]
    overall: TimeClassRecord
    byClass: Record<string, TimeClassRecord>
    taggedRecords: TaggedRecords
}

export interface GetOpeningStatsResponse {
    byOpening: Record<string, OpeningRecord>
}

export interface GetRecentGamesRequest {
    filter: GameFilter
    limit: number
    offset: number
    brilliantOnly: boolean
}

export interface GetRecentGamesResponse {
    games: RecentGameItem[]
    total: number
}

export interface GetSessionsRequest {
    timezone: string
    timezoneOffsetMinutes: number
}

export interface GetSessionsResponse {
    sessions: SessionSummary[]
}

export interface GetGameLeaderboardsResponse {
    mostAccurate: LeaderboardGame[]
    mostBrilliant: LeaderboardGame[]
    quickestWins: LeaderboardGame[]
    mostCompetitive: LeaderboardGame[]
    biggestUpsets: LeaderboardGame[]
    analyzedGames: number
}

export interface GetGameDetailRequest {
    gameId: string
}

export interface PositionHistory {
    firstLosingMove: number
    recovered: boolean
}

export interface GetGameDetailResponse {
    position?: PositionHistory
    game: RecentGameItem
    pgn: string
    boardSvg: string
    boardSvgs: string[]
    analysisStatus: number
    analysisDepth: number
    whiteAccuracy: number
    blackAccuracy: number
    moves: MoveAnalysisItem[]
    errorMessage: string
    analyzedAt: number
    tags: string[]
    story?: GameStory
}

export interface GameStory {
    category: string
    title: string
    description: string
    score: number
}

export interface RequestGameAnalysisRequest {
    gameId: string
}

export interface RequestGameAnalysisResponse {
    queued: boolean
    status: number
    error: string
}

export interface RequestAllGameAnalysisRequest {
}

export interface RequestAllGameAnalysisResponse {
    queued: number
    error: string
}

export interface GetRatingHistoryResponse {
    points: RatingPoint[]
}

export interface GetWinRateTrendResponse {
    buckets: WinRateBucket[]
}

export interface GetAccuracyTrendResponse {
    points: AccuracyPoint[]
}

export interface ExportPgnRequest {
    filter: GameFilter
}

export interface ExportPgnResponse {
    pgn: string
    count: number
}

export interface GetFrequentOpponentsResponse {
    opponents: FrequentOpponentRecord[]
}

export interface GetOpeningGamesRequest {
    opening: string
    variation: string
    subLine: string
    color: string
    filter: GameFilter
    limit: number
    offset: number
}

export interface GetOpeningGamesResponse {
    games: RecentGameItem[]
    total: number
    aggregate: OpeningGamesAggregate
}

export interface GetOpeningTrendRequest {
    opening: string
    variation: string
    subLine: string
    color: string
    filter: GameFilter
}

export interface GetOpeningTrendResponse {
    buckets: WinRateBucket[]
}

export interface GetStreaksResponse {
    currentWinStreak: number
    longestWinStreak: number
    currentDailyStreak: number
    longestDailyStreak: number
}

export interface GetMissedWinsResponse {
    games: MissedWinGame[]
}

export interface GetSavedGamesResponse {
    games: MissedWinGame[]
}

export interface PerformanceEndpointSummary {
    path: string
    count: number
    slowCount: number
    errorCount: number
    totalMs: number
    averageMs: number
    maxMs: number
    lastStatus: number
    lastDurationMs: number
    lastSeen: number
}

export interface PerformanceRequestSample {
    path: string
    method: string
    status: number
    durationMs: number
    at: number
}

export interface AdminUserSummary {
    id: number
    name: string
    email: string
    isAdmin: boolean
    authProvider: string
    creation: number
    lastLogin: number
    chesscomUsername: string
    gameCount: number
    lastGameAt: number
    followedAccounts: number
    activeSessions: number
}

export interface FollowedChessAccountResponse {
    chesscomUsername: string
    followedAt: number
}

export interface TimeClassRecord {
    wins: number
    losses: number
    draws: number
}

export interface TaggedRecords {
    analyzedGames: number
    hadWinningPosition: BinaryPositionRecord
    opponentNeverHadWinningPosition: BinaryPositionRecord
}

export interface OpeningRecord {
    eco: string
    asWhite: ColorRecord
    asBlack: ColorRecord
    variations: Record<string, VariationRecord>
}

export interface RecentGameItem {
    id: string
    whiteUsername: string
    whiteRating: number
    blackUsername: string
    blackRating: number
    timeClass: string
    timeControl: string
    result: string
    userColor: string
    startTime: number
    opening: string
    openingEco: string
    transposedTo: string
    analysisStatus: number
    whiteAccuracy: number
    blackAccuracy: number
    hasBrilliant: boolean
    story?: GameStory
}

export interface SessionSummary {
    date: string
    timeClass: string
    record: TimeClassRecord
    gameCount: number
    startedAt: number
    endedAt: number
}

export interface LeaderboardGame {
    game: RecentGameItem
    accuracy: number
    brilliantMoves: number
    moveCount: number
    competitivePct: number
    ratingDiff: number
}

export interface MoveAnalysisItem {
    moveNumber: number
    color: string
    movePlayed: string
    bestMove: string
    evaluation: number
    isMate: boolean
    mateIn: number
    accuracy: number
    moveQuality: string
    brilliant: boolean
    brilliantReason: string
}

export interface RatingPoint {
    startTime: number
    rating: number
    result: string
    timeClass: string
}

export interface WinRateBucket {
    periodStart: number
    wins: number
    losses: number
    draws: number
}

export interface AccuracyPoint {
    startTime: number
    accuracy: number
    rollingAvg: number
    result: string
    timeClass: string
}

export interface FrequentOpponentRecord {
    username: string
    games: number
    wins: number
    losses: number
    draws: number
    avgRating: number
}

export interface OpeningGamesAggregate {
    wins: number
    losses: number
    draws: number
    avgAccuracy: number
    accuracyCount: number
}

export interface MissedWinGame {
    gameId: string
    opponent: string
    opponentRating: number
    userColor: string
    result: string
    opening: string
    startTime: number
    peakEval: number
    peakEvalMove: number
    timeClass: string
}

export interface BinaryPositionRecord {
    yes: number
    no: number
}

export interface ColorRecord {
    wins: number
    losses: number
    draws: number
    openingEvalSum: number
    openingEvalN: number
    transposed: number
}

export interface VariationRecord {
    asWhite: ColorRecord
    asBlack: ColorRecord
    subLines: Record<string, SubLineRecord>
}

export interface SubLineRecord {
    asWhite: ColorRecord
    asBlack: ColorRecord
}

export async function CreateAccount(data: CreateAccountRequest): Promise<rpc.Response<CreateAccountResponse>> {
    return await rpc.call<CreateAccountResponse>('CreateAccount', JSON.stringify(data));
}

export async function GetAuthContext(data: Empty): Promise<rpc.Response<AuthResponse>> {
    return await rpc.call<AuthResponse>('GetAuthContext', JSON.stringify(data));
}

export async function GetAdminContext(data: Empty): Promise<rpc.Response<AdminContextResponse>> {
    return await rpc.call<AdminContextResponse>('GetAdminContext', JSON.stringify(data));
}

export async function GetPerformanceInfo(data: Empty): Promise<rpc.Response<PerformanceInfoResponse>> {
    return await rpc.call<PerformanceInfoResponse>('GetPerformanceInfo', JSON.stringify(data));
}

export async function GetRegisteredUsers(data: Empty): Promise<rpc.Response<GetRegisteredUsersResponse>> {
    return await rpc.call<GetRegisteredUsersResponse>('GetRegisteredUsers', JSON.stringify(data));
}

export async function SetChessUsername(data: SetChessUsernameRequest): Promise<rpc.Response<SetChessUsernameResponse>> {
    return await rpc.call<SetChessUsernameResponse>('SetChessUsername', JSON.stringify(data));
}

export async function LookUpChessAccount(data: ChessAccountRequest): Promise<rpc.Response<ChessAccountResponse>> {
    return await rpc.call<ChessAccountResponse>('LookUpChessAccount', JSON.stringify(data));
}

export async function AddFollowedChessAccount(data: ChessAccountRequest): Promise<rpc.Response<ChessAccountResponse>> {
    return await rpc.call<ChessAccountResponse>('AddFollowedChessAccount', JSON.stringify(data));
}

export async function RemoveFollowedChessAccount(data: ChessAccountRequest): Promise<rpc.Response<ChessAccountResponse>> {
    return await rpc.call<ChessAccountResponse>('RemoveFollowedChessAccount', JSON.stringify(data));
}

export async function GetFollowedChessAccounts(data: Empty): Promise<rpc.Response<GetFollowedChessAccountsResponse>> {
    return await rpc.call<GetFollowedChessAccountsResponse>('GetFollowedChessAccounts', JSON.stringify(data));
}

export async function GetChessProfile(data: Empty): Promise<rpc.Response<GetChessProfileResponse>> {
    return await rpc.call<GetChessProfileResponse>('GetChessProfile', JSON.stringify(data));
}

export async function SyncGames(data: Empty): Promise<rpc.Response<SyncGamesResponse>> {
    return await rpc.call<SyncGamesResponse>('SyncGames', JSON.stringify(data));
}

export async function GetGameStats(data: GameFilter): Promise<rpc.Response<GetGameStatsResponse>> {
    return await rpc.call<GetGameStatsResponse>('GetGameStats', JSON.stringify(data));
}

export async function GetOpeningStats(data: GameFilter): Promise<rpc.Response<GetOpeningStatsResponse>> {
    return await rpc.call<GetOpeningStatsResponse>('GetOpeningStats', JSON.stringify(data));
}

export async function GetRecentGames(data: GetRecentGamesRequest): Promise<rpc.Response<GetRecentGamesResponse>> {
    return await rpc.call<GetRecentGamesResponse>('GetRecentGames', JSON.stringify(data));
}

export async function GetSessions(data: GetSessionsRequest): Promise<rpc.Response<GetSessionsResponse>> {
    return await rpc.call<GetSessionsResponse>('GetSessions', JSON.stringify(data));
}

export async function GetGameLeaderboards(data: Empty): Promise<rpc.Response<GetGameLeaderboardsResponse>> {
    return await rpc.call<GetGameLeaderboardsResponse>('GetGameLeaderboards', JSON.stringify(data));
}

export async function GetGameDetail(data: GetGameDetailRequest): Promise<rpc.Response<GetGameDetailResponse>> {
    return await rpc.call<GetGameDetailResponse>('GetGameDetail', JSON.stringify(data));
}

export async function RequestGameAnalysis(data: RequestGameAnalysisRequest): Promise<rpc.Response<RequestGameAnalysisResponse>> {
    return await rpc.call<RequestGameAnalysisResponse>('RequestGameAnalysis', JSON.stringify(data));
}

export async function RequestAllGameAnalysis(data: RequestAllGameAnalysisRequest): Promise<rpc.Response<RequestAllGameAnalysisResponse>> {
    return await rpc.call<RequestAllGameAnalysisResponse>('RequestAllGameAnalysis', JSON.stringify(data));
}

export async function GetRatingHistory(data: GameFilter): Promise<rpc.Response<GetRatingHistoryResponse>> {
    return await rpc.call<GetRatingHistoryResponse>('GetRatingHistory', JSON.stringify(data));
}

export async function GetWinRateTrend(data: GameFilter): Promise<rpc.Response<GetWinRateTrendResponse>> {
    return await rpc.call<GetWinRateTrendResponse>('GetWinRateTrend', JSON.stringify(data));
}

export async function GetAccuracyTrend(data: GameFilter): Promise<rpc.Response<GetAccuracyTrendResponse>> {
    return await rpc.call<GetAccuracyTrendResponse>('GetAccuracyTrend', JSON.stringify(data));
}

export async function ExportPgn(data: ExportPgnRequest): Promise<rpc.Response<ExportPgnResponse>> {
    return await rpc.call<ExportPgnResponse>('ExportPgn', JSON.stringify(data));
}

export async function GetFrequentOpponents(data: GameFilter): Promise<rpc.Response<GetFrequentOpponentsResponse>> {
    return await rpc.call<GetFrequentOpponentsResponse>('GetFrequentOpponents', JSON.stringify(data));
}

export async function GetOpeningGames(data: GetOpeningGamesRequest): Promise<rpc.Response<GetOpeningGamesResponse>> {
    return await rpc.call<GetOpeningGamesResponse>('GetOpeningGames', JSON.stringify(data));
}

export async function GetOpeningTrend(data: GetOpeningTrendRequest): Promise<rpc.Response<GetOpeningTrendResponse>> {
    return await rpc.call<GetOpeningTrendResponse>('GetOpeningTrend', JSON.stringify(data));
}

export async function GetStreaks(data: Empty): Promise<rpc.Response<GetStreaksResponse>> {
    return await rpc.call<GetStreaksResponse>('GetStreaks', JSON.stringify(data));
}

export async function GetMissedWins(data: GameFilter): Promise<rpc.Response<GetMissedWinsResponse>> {
    return await rpc.call<GetMissedWinsResponse>('GetMissedWins', JSON.stringify(data));
}

export async function GetSavedGames(data: GameFilter): Promise<rpc.Response<GetSavedGamesResponse>> {
    return await rpc.call<GetSavedGamesResponse>('GetSavedGames', JSON.stringify(data));
}

