package invoke

import (
	"github.com/iznilul/gsgrpclib/invoke/booking"
	"github.com/iznilul/gsgrpclib/invoke/business"
	"github.com/iznilul/gsgrpclib/invoke/track"
	"github.com/iznilul/gsgrpclib/invoke/wecom"
)

// Re-exports for backwards compatibility. Prefer importing the subpackages directly.
var (
	InvokeBookingRPCCalculateUserIndicator               = booking.InvokeBookingRPCCalculateUserIndicator
	InvokeBookingRPCQueryDataInTimeScope                 = booking.InvokeBookingRPCQueryDataInTimeScope
	InvokeBookingRPCQueryIndicatorCount                  = booking.InvokeBookingRPCQueryIndicatorCount
	InvokeBookingRPCQueryIndicatorCountInBatch           = booking.InvokeBookingRPCQueryIndicatorCountInBatch
	InvokeBookingRPCQueryIndicatorDetail                 = booking.InvokeBookingRPCQueryIndicatorDetail
	InvokeRPCGetGiftList                                 = booking.InvokeRPCGetGiftList
	InvokeRpcBookingFindMiniUser                         = booking.InvokeRpcBookingFindMiniUser
	InvokeRpcBookingFindMiniUserList                     = booking.InvokeRpcBookingFindMiniUserList
	InvokeRpcBookingFindMiniUserListByOpenIDList         = booking.InvokeRpcBookingFindMiniUserListByOpenIDList
	InvokeRpcBookingSendMiniMsg                          = booking.InvokeRpcBookingSendMiniMsg
	InvokeBusinessRPCCalculateUserIndicator              = business.InvokeBusinessRPCCalculateUserIndicator
	InvokeBusinessRPCQueryIndicatorCountInBatch          = business.InvokeBusinessRPCQueryIndicatorCountInBatch
	InvokeGenerateRecordInMonth                          = business.InvokeGenerateRecordInMonth
	InvokeRPCQueryIndicatorCount                         = business.InvokeRPCQueryIndicatorCount
	InvokeRPCQueryIndicatorDetail                        = business.InvokeRPCQueryIndicatorDetail
	InvokeRPCSyncOrderProfit                             = business.InvokeRPCSyncOrderProfit
	InvokeRpcBusinessFindProcInstByChatID                = business.InvokeRpcBusinessFindProcInstByChatID
	InvokeRpcBusinessUpdateCustomerRemark                = business.InvokeRpcBusinessUpdateCustomerRemark
	InvokeRpcBusinessUpdateGroupChatName                 = business.InvokeRpcBusinessUpdateGroupChatName
	InvokeRpcBusinessUpdateMiniAndAccount                = business.InvokeRpcBusinessUpdateMiniAndAccount
	InvokeRpcBusinessUpdateNotifyMode                    = business.InvokeRpcBusinessUpdateNotifyMode
	InvokeRpcFindContentNoList                           = business.InvokeRpcFindContentNoList
	InvokeRpcFindOrderInfo                               = business.InvokeRpcFindOrderInfo
	InvokeRpcGenerateOrder                               = business.InvokeRpcGenerateOrder
	InvokeRpcUpdateTrack                                 = business.InvokeRpcUpdateTrack
	GenerateRequestAO                                    = track.GenerateRequestAO
	InvokeRpcTrackFindWcwContentNoListBySerialNumberList = track.InvokeRpcTrackFindWcwContentNoListBySerialNumberList
	InvokeRpcTrackFindWcwHistoryTrackList                = track.InvokeRpcTrackFindWcwHistoryTrackList
	InvokeRpcTrackFindWcwOngoingTrackList                = track.InvokeRpcTrackFindWcwOngoingTrackList
	InvokeRpcTrackFindWcwTrackListBySerialNumber         = track.InvokeRpcTrackFindWcwTrackListBySerialNumber
	InvokeRpcTrackFindWcwStationList                     = track.InvokeRpcTrackFindWcwStationList
	InvokeRpcTrackFinishWcwTrack                         = track.InvokeRpcTrackFinishWcwTrack
	InvokeRpcTrackQueryDataInTimeScope                   = track.InvokeRpcTrackQueryDataInTimeScope
	InvokeRpcTrackQueryFieldList                         = track.InvokeRpcTrackQueryFieldList
	InvokeRpcTrackSendWcwSyncRequest                     = track.InvokeRpcTrackSendWcwSyncRequest
	InvokeRpcTrackSyncWcwTrack                           = track.InvokeRpcTrackSyncWcwTrack
	InvokeRpcTrackFinishTujunLocation                    = track.InvokeRpcTrackFinishTujunLocation
	InvokeRpcTrackSyncTujunLocation                      = track.InvokeRpcTrackSyncTujunLocation
	InvokeRpcTrackFindTujunLocationList                  = track.InvokeRpcTrackFindTujunLocationList
	InvokeRpcTrackFindTujunLocationListBySerialNumber    = track.InvokeRpcTrackFindTujunLocationListBySerialNumber
	InvokeRpcTrackFindTujunUnsubscribedDevices           = track.InvokeRpcTrackFindTujunUnsubscribedDevices
	InvokeRpcTrackFindTujunSubscribedDevices             = track.InvokeRpcTrackFindTujunSubscribedDevices
	InvokeRpcTrackFindTujunHistorySubscribedDevices      = track.InvokeRpcTrackFindTujunHistorySubscribedDevices
	InvokeRpcTrackSubscribeTujun                         = track.InvokeRpcTrackSubscribeTujun
	InvokeRpcTrackPauseSubscribe                         = track.InvokeRpcTrackPauseSubscribe
	TrackSaveManualGeoLocation                           = track.InvokeRpcTrackSaveManualGeoLocation
	TrackFindManualGeoLocationListBySerialNumber         = track.InvokeRpcTrackFindManualGeoLocationListBySerialNumber
	TrackFindManualGeoLocationByContentNo                = track.InvokeRpcTrackFindManualGeoLocationByContentNo
	InvokeQuerySupplierBySpNoList                        = wecom.InvokeQuerySupplierBySpNoList
	InvokeRPCFindClaimedCustomer                         = wecom.InvokeRPCFindClaimedCustomer
	InvokeRPCGenerateReportRecord                        = wecom.InvokeRPCGenerateReportRecord
	InvokeRPCGetNeedNotifyCustomerList                   = wecom.InvokeRPCGetNeedNotifyCustomerList
	InvokeRPCJudgeTodayIsWorkday                         = wecom.InvokeRPCJudgeTodayIsWorkday
	InvokeRPCListCustomerPointRecord                     = wecom.InvokeRPCListCustomerPointRecord
	InvokeRPCListUserByCond                              = wecom.InvokeRPCListUserByCond
	InvokeRPCQueryHalfDayLeaveMap                        = wecom.InvokeRPCQueryHalfDayLeaveMap
	InvokeRPCSaveCustomerPointRecord                     = wecom.InvokeRPCSaveCustomerPointRecord
	InvokeRpcAddCustomer                                 = wecom.InvokeRpcAddCustomer
	InvokeRpcFindAccountUserList                         = wecom.InvokeRpcFindAccountUserList
	InvokeRpcFindCustomerCouldBeSelectedList             = wecom.InvokeRpcFindCustomerCouldBeSelectedList
	InvokeRpcFindCustomerGroupList                       = wecom.InvokeRpcFindCustomerGroupList
	InvokeRpcFindNotifyGroups                            = wecom.InvokeRpcFindNotifyGroups
	InvokeRpcFindCustomerList                            = wecom.InvokeRpcFindCustomerList
	InvokeRpcFlushAccountUser                            = wecom.InvokeRpcFlushAccountUser
	InvokeRpcFlushContactWay                             = wecom.InvokeRpcFlushContactWay
	InvokeRpcFlushCustomer                               = wecom.InvokeRpcFlushCustomer
	InvokeRpcFlushCustomerGroup                          = wecom.InvokeRpcFlushCustomerGroup
	InvokeRpcGetAccountTagList                           = wecom.InvokeRpcGetAccountTagList
	InvokeRpcGetAccountUserList                          = wecom.InvokeRpcGetAccountUserList
	InvokeRpcGetAccountUserListByOpenIDList              = wecom.InvokeRpcGetAccountUserListByOpenIDList
	InvokeRpcGetAllUserList                              = wecom.InvokeRpcGetAllUserList
	InvokeRpcGetApprovalDetail                           = wecom.InvokeRpcGetApprovalDetail
	InvokeRpcGetApprovalList                             = wecom.InvokeRpcGetApprovalList
	InvokeRpcGetApprovalTemplate                         = wecom.InvokeRpcGetApprovalTemplate
	InvokeRpcCreateApproval                              = wecom.InvokeRpcCreateApproval
	InvokeRpcGetBusinessCustomer                         = wecom.InvokeRpcGetBusinessCustomer
	InvokeRpcGetCheckInData                              = wecom.InvokeRpcGetCheckInData
	InvokeRpcGetCustomerGroup                            = wecom.InvokeRpcGetCustomerGroup
	InvokeRpcGetCustomerGroupChat                        = wecom.InvokeRpcGetCustomerGroupChat
	InvokeRpcGetCustomerGroupChatByChatID                = wecom.InvokeRpcGetCustomerGroupChatByChatID
	InvokeRpcGetCustomerGroupList                        = wecom.InvokeRpcGetCustomerGroupList
	InvokeRpcGetCustomerInRobotChat                      = wecom.InvokeRpcGetCustomerInRobotChat
	InvokeRpcGetCustomerPointRecord                      = wecom.InvokeRpcGetCustomerPointRecord
	InvokeRpcGetDepartmentTree                           = wecom.InvokeRpcGetDepartmentTree
	InvokeRpcGetFindEnumMap                              = wecom.InvokeRpcGetFindEnumMap
	InvokeRpcGetHRFields                                 = wecom.InvokeRpcGetHRFields
	InvokeRpcGetHRStaffInfo                              = wecom.InvokeRpcGetHRStaffInfo
	InvokeRpcGetJournalData                              = wecom.InvokeRpcGetJournalData
	InvokeRpcGetOauthCallBackURL                         = wecom.InvokeRpcGetOauthCallBackURL
	InvokeRpcGetReportDetail                             = wecom.InvokeRpcGetReportDetail
	InvokeRpcGetReportList                               = wecom.InvokeRpcGetReportList
	InvokeRpcGetReportStatList                           = wecom.InvokeRpcGetReportStatList
	InvokeRpcGetRoleByUserID                             = wecom.InvokeRpcGetRoleByUserID
	InvokeRpcGetRoleList                                 = wecom.InvokeRpcGetRoleList
	InvokeRpcGetUserByRoleName                           = wecom.InvokeRpcGetUserByRoleName
	InvokeRpcGetUserDetailByUserID                       = wecom.InvokeRpcGetUserDetailByUserID
	InvokeRpcGetUserDetailList                           = wecom.InvokeRpcGetUserDetailList
	InvokeRpcGetUserIdentity                             = wecom.InvokeRpcGetUserIdentity
	InvokeRpcGetUserInfo                                 = wecom.InvokeRpcGetUserInfo
	InvokeRpcGetUserList                                 = wecom.InvokeRpcGetUserList
	InvokeRpcGetUserQrCodeList                           = wecom.InvokeRpcGetUserQrCodeList
	InvokeRpcModifyAccountUserRemark                     = wecom.InvokeRpcModifyAccountUserRemark
	InvokeRpcQueryCustomerGroupByCond                    = wecom.InvokeRpcQueryCustomerGroupByCond
	InvokeRpcQueryNameByType                             = wecom.InvokeRpcQueryNameByType
	InvokeRpcSendAccountProcMsg                          = wecom.InvokeRpcSendAccountProcMsg
	InvokeRpcSendAccountTrackMsg                         = wecom.InvokeRpcSendAccountTrackMsg
	InvokeRpcSendTextMsg                                 = wecom.InvokeRpcSendTextMsg
	InvokeRpcSendWarnMsg                                 = wecom.InvokeRpcSendWarnMsg
	InvokeRpcSyncAcademy                                 = wecom.InvokeRpcSyncAcademy
	InvokeRpcSyncAccountUser                             = wecom.InvokeRpcSyncAccountUser
	InvokeRpcSyncContactWayList                          = wecom.InvokeRpcSyncContactWayList
	InvokeRpcSyncCourse                                  = wecom.InvokeRpcSyncCourse
	InvokeRpcSyncCustomerGroup                           = wecom.InvokeRpcSyncCustomerGroup
	InvokeRpcSyncInternshipPlan                          = wecom.InvokeRpcSyncInternshipPlan
	InvokeRpcSyncTraining                                = wecom.InvokeRpcSyncTraining
	InvokeRpcUpdateCustomerRemark                        = wecom.InvokeRpcUpdateCustomerRemark
	InvokeRpcUpdateSupplier                              = wecom.InvokeRpcUpdateSupplier
	InvokeRpcUpdateHRStaffInfo                           = wecom.InvokeRpcUpdateHRStaffInfo
	InvokeRpcWecomFindBusinessCustomerList               = wecom.InvokeRpcWecomFindBusinessCustomerList
	InvokeRpcWecomFindSupplierList                       = wecom.InvokeRpcWecomFindSupplierList
	InvokeRpcWecomQueryFieldList                         = wecom.InvokeRpcWecomQueryFieldList
	InvokeRpcWecomSyncBusinessCustomer                   = wecom.InvokeRpcWecomSyncBusinessCustomer
	InvokeRpcWecomSyncSupplier                           = wecom.InvokeRpcWecomSyncSupplier
	InvokeRpcWecomUpdateBusinessCustomer                 = wecom.InvokeRpcWecomUpdateBusinessCustomer
	InvokeWecomRPCCalculateUserIndicator                 = wecom.InvokeWecomRPCCalculateUserIndicator
	InvokeWecomRPCQueryIndicatorCount                    = wecom.InvokeWecomRPCQueryIndicatorCount
	InvokeWecomRPCQueryIndicatorCountInBatch             = wecom.InvokeWecomRPCQueryIndicatorCountInBatch
	InvokeWecomRPCQueryIndicatorDetail                   = wecom.InvokeWecomRPCQueryIndicatorDetail
	InvokeWecomRpcQueryDataInTimeScope                   = wecom.InvokeWecomRpcQueryDataInTimeScope
	InvokeWecomRpcUpdateUser                             = wecom.InvokeWecomRpcUpdateUser
)

// TrackManualGeoAO re-exports the manual geo point payload type for callers
// that import only the root invoke package.
type TrackManualGeoAO = track.ManualGeoAO
