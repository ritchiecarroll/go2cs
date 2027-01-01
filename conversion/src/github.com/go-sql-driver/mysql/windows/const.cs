// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2012 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using runtime = runtime_package;

partial class mysql_package {

internal const bool debug = false;
internal static readonly @string defaultAuthPlugin = "mysql_native_password"u8;
internal static UntypedInt defaultMaxAllowedPacket => /* 64 << 20 */ 67108864;
internal static UntypedInt minProtocolVersion => 10;
internal static UntypedInt maxPacketSize => /* 1<<24 - 1 */ 16777215;
internal static readonly @string timeFormat = "2006-01-02 15:04:05.999999"u8;
internal static readonly @string connAttrClientName = "_client_name"u8;
internal static readonly @string connAttrClientNameValue = "Go-MySQL-Driver"u8;
internal static readonly @string connAttrOS = "_os"u8;
internal static readonly @string connAttrOSValue = "windows";
internal static readonly @string connAttrPlatform = "_platform"u8;
internal static readonly @string connAttrPlatformValue = "amd64";
internal static readonly @string connAttrPid = "_pid"u8;
internal static readonly @string connAttrServerHost = "_server_host"u8;

internal const byte iOK = 0x00;
internal const byte iAuthMoreData = 0x01;
internal const byte iLocalInFile = 0xfb;
internal const byte iEOF = 0xfe;
internal const byte iERR = 0xff;

partial struct capabilityFlag /*num:uint32*/;

internal static capabilityFlag clientMySQL => /* 1 << iota */ 1;
internal static capabilityFlag clientFoundRows => 2;
internal static capabilityFlag clientLongFlag => 4;
internal static capabilityFlag clientConnectWithDB => 8;
internal static capabilityFlag clientNoSchema => 16;
internal static capabilityFlag clientCompress => 32;
internal static capabilityFlag clientODBC => 64;
internal static capabilityFlag clientLocalFiles => 128;
internal static capabilityFlag clientIgnoreSpace => 256;
internal static capabilityFlag clientProtocol41 => 512;
internal static capabilityFlag clientInteractive => 1024;
internal static capabilityFlag clientSSL => 2048;
internal static capabilityFlag clientIgnoreSIGPIPE => 4096;
internal static capabilityFlag clientTransactions => 8192;
internal static capabilityFlag clientReserved => 16384;
internal static capabilityFlag clientSecureConn => 32768;
internal static capabilityFlag clientMultiStatements => 65536;
internal static capabilityFlag clientMultiResults => 131072;
internal static capabilityFlag clientPSMultiResults => 262144;
internal static capabilityFlag clientPluginAuth => 524288;
internal static capabilityFlag clientConnectAttrs => 1048576;
internal static capabilityFlag clientPluginAuthLenEncClientData => 2097152;
internal static capabilityFlag clientCanHandleExpiredPasswords => 4194304;
internal static capabilityFlag clientSessionTrack => 8388608;
internal static capabilityFlag clientDeprecateEOF => 16777216;

partial struct extendedCapabilityFlag /*num:uint32*/;

internal static extendedCapabilityFlag progressIndicator => /* 1 << iota */ 1;
internal static extendedCapabilityFlag clientComMulti => 2;
internal static extendedCapabilityFlag clientStmtBulkOperations => 4;
internal static extendedCapabilityFlag clientExtendedMetadata => 8;
internal static extendedCapabilityFlag clientCacheMetadata => 16;
internal static extendedCapabilityFlag clientUnitBulkResult => 32;

internal const byte comQuit = /* iota + 1 */ 1;
internal const byte comInitDB = 2;
internal const byte comQuery = 3;
internal const byte comFieldList = 4;
internal const byte comCreateDB = 5;
internal const byte comDropDB = 6;
internal const byte comRefresh = 7;
internal const byte comShutdown = 8;
internal const byte comStatistics = 9;
internal const byte comProcessInfo = 10;
internal const byte comConnect = 11;
internal const byte comProcessKill = 12;
internal const byte comDebug = 13;
internal const byte comPing = 14;
internal const byte comTime = 15;
internal const byte comDelayedInsert = 16;
internal const byte comChangeUser = 17;
internal const byte comBinlogDump = 18;
internal const byte comTableDump = 19;
internal const byte comConnectOut = 20;
internal const byte comRegisterSlave = 21;
internal const byte comStmtPrepare = 22;
internal const byte comStmtExecute = 23;
internal const byte comStmtSendLongData = 24;
internal const byte comStmtClose = 25;
internal const byte comStmtReset = 26;
internal const byte comSetOption = 27;
internal const byte comStmtFetch = 28;

partial struct fieldType /*num:byte*/;

internal static fieldType fieldTypeDecimal => /* iota */ 0;
internal static fieldType fieldTypeTiny => 1;
internal static fieldType fieldTypeShort => 2;
internal static fieldType fieldTypeLong => 3;
internal static fieldType fieldTypeFloat => 4;
internal static fieldType fieldTypeDouble => 5;
internal static fieldType fieldTypeNULL => 6;
internal static fieldType fieldTypeTimestamp => 7;
internal static fieldType fieldTypeLongLong => 8;
internal static fieldType fieldTypeInt24 => 9;
internal static fieldType fieldTypeDate => 10;
internal static fieldType fieldTypeTime => 11;
internal static fieldType fieldTypeDateTime => 12;
internal static fieldType fieldTypeYear => 13;
internal static fieldType fieldTypeNewDate => 14;
internal static fieldType fieldTypeVarChar => 15;
internal static fieldType fieldTypeBit => 16;
internal static fieldType fieldTypeVector => /* iota + 0xf2 */ 242;
internal static fieldType fieldTypeInvalid => 243;
internal static fieldType fieldTypeBool => 244;
internal static fieldType fieldTypeJSON => 245;
internal static fieldType fieldTypeNewDecimal => 246;
internal static fieldType fieldTypeEnum => 247;
internal static fieldType fieldTypeSet => 248;
internal static fieldType fieldTypeTinyBLOB => 249;
internal static fieldType fieldTypeMediumBLOB => 250;
internal static fieldType fieldTypeLongBLOB => 251;
internal static fieldType fieldTypeBLOB => 252;
internal static fieldType fieldTypeVarString => 253;
internal static fieldType fieldTypeString => 254;
internal static fieldType fieldTypeGeometry => 255;

partial struct fieldFlag /*num:uint16*/;

internal static fieldFlag flagNotNULL => /* 1 << iota */ 1;
internal static fieldFlag flagPriKey => 2;
internal static fieldFlag flagUniqueKey => 4;
internal static fieldFlag flagMultipleKey => 8;
internal static fieldFlag flagBLOB => 16;
internal static fieldFlag flagUnsigned => 32;
internal static fieldFlag flagZeroFill => 64;
internal static fieldFlag flagBinary => 128;
internal static fieldFlag flagEnum => 256;
internal static fieldFlag flagAutoIncrement => 512;
internal static fieldFlag flagTimestamp => 1024;
internal static fieldFlag flagSet => 2048;
internal static fieldFlag flagUnknown1 => 4096;
internal static fieldFlag flagUnknown2 => 8192;
internal static fieldFlag flagUnknown3 => 16384;
internal static fieldFlag flagUnknown4 => 32768;

partial struct statusFlag /*num:uint16*/;

internal static statusFlag statusInTrans => /* 1 << iota */ 1;
internal static statusFlag statusInAutocommit => 2;
internal static statusFlag statusReserved => 4;
internal static statusFlag statusMoreResultsExists => 8;
internal static statusFlag statusNoGoodIndexUsed => 16;
internal static statusFlag statusNoIndexUsed => 32;
internal static statusFlag statusCursorExists => 64;
internal static statusFlag statusLastRowSent => 128;
internal static statusFlag statusDbDropped => 256;
internal static statusFlag statusNoBackslashEscapes => 512;
internal static statusFlag statusMetadataChanged => 1024;
internal static statusFlag statusQueryWasSlow => 2048;
internal static statusFlag statusPsOutParams => 4096;
internal static statusFlag statusInTransReadonly => 8192;
internal static statusFlag statusSessionStateChanged => 16384;

internal static UntypedInt cachingSha2PasswordRequestPublicKey => 2;
internal static UntypedInt cachingSha2PasswordFastAuthSuccess => 3;
internal static UntypedInt cachingSha2PasswordPerformFullAuthentication => 4;

} // end mysql_package
