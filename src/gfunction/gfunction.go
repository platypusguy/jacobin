/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package gfunction

import (
	"fmt"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/exceptions"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/jacobinSrc"
	"jacobin/src/gfunction/javaAwt"
	"jacobin/src/gfunction/javaIo"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/gfunction/javaMath"
	"jacobin/src/gfunction/javaNet"
	"jacobin/src/gfunction/javaNio"
	"jacobin/src/gfunction/javaSecurity"
	"jacobin/src/gfunction/javaSql"
	"jacobin/src/gfunction/javaText"
	"jacobin/src/gfunction/javaTime"
	"jacobin/src/gfunction/javaUtil"
	"jacobin/src/gfunction/javaxCrypto"
	"jacobin/src/gfunction/javaxNet"
	"jacobin/src/gfunction/jdkInternal"
	"jacobin/src/gfunction/misc"
	"jacobin/src/gfunction/sunMisc"
	"jacobin/src/gfunction/sunSecurity"
	"jacobin/src/globals"
	"jacobin/src/stringPool"
	"jacobin/src/trace"
	"jacobin/src/util"
	"strings"
)

// MTableLoadGFunctions loads the Go methods from files that contain them. It does this
// by calling the Load_* function in each of those files to load whatever Go functions
// they make available.
func MTableLoadGFunctions(MTable *classloader.MT) {

	// Load traps first, then override with our implementations for Files
	// so any methods we implement replace trapped entries.

	// java/awt/*
	javaAwt.Load_Awt_Color()
	javaAwt.Load_Awt_Graphics_Environment()
	javaAwt.Load_Awt_Toolkit()

	// java/io/*
	javaIo.Load_Io_BufferedInputStream()
	javaIo.Load_Io_BufferedOutputStream()
	javaIo.Load_Io_BufferedReader()
	javaIo.Load_Io_BufferedWriter()
	javaIo.Load_Io_ByteArrayInputStream()
	javaIo.Load_Io_ByteArrayOutputStream()
	javaIo.Load_Io_Console()
	javaIo.Load_Io_DataInputStream()
	javaIo.Load_Io_DataOutputStream()
	javaIo.Load_Io_File()
	javaIo.Load_Io_FileInputStream()
	javaIo.Load_Io_FileOutputStream()
	javaIo.Load_Io_FileReader()
	javaIo.Load_Io_FileWriter()
	javaIo.Load_Io_FilterInputStream()
	javaIo.Load_Io_FilterOutputStream()
	javaIo.Load_Io_IOException()
	javaIo.Load_Io_InputStream()
	javaIo.Load_Io_InputStreamReader()
	javaIo.Load_Io_InterruptedIOException()
	javaIo.Load_Io_OutputStream()
	javaIo.Load_Io_OutputStreamWriter()
	javaIo.Load_Io_PrintStream()
	javaIo.Load_Io_PushbackInputStream()
	javaIo.Load_Io_RandomAccessFile()

	// java/lang/*
	javaLang.ClassClinitIsh() // Special case clinit for java/lang/Class.
	javaLang.Load_Lang_Boolean()
	javaLang.Load_Lang_Byte()
	javaLang.Load_Lang_Character()
	javaLang.Load_Lang_CharSequence()
	javaLang.Load_Lang_Class()
	javaLang.Load_Lang_Classloader()
	javaLang.Load_Lang_Double()
	javaLang.Load_Lang_Enum()
	javaLang.Load_Lang_Float()
	javaLang.Load_Lang_Integer()
	javaLang.Load_Lang_Invoke_ConcatStringElements()
	javaLang.Load_Lang_Invoke_ConstantCallSite()
	javaLang.Load_Lang_Invoke_LambdaMetafactory()
	javaLang.Load_Lang_Invoke_MethodHandle()
	javaLang.Load_Lang_Invoke_MethodType()
	javaLang.Load_Lang_Invoke_StringConcatFactory()
	javaLang.Load_Lang_Long()
	javaLang.Load_Lang_Math()
	javaLang.Load_Lang_Object()
	javaLang.Load_Lang_Process()
	javaLang.Load_Lang_Process_Builder()
	javaLang.Load_Lang_Process_Handle_Impl()
	javaLang.Load_Lang_Record()
	javaLang.Load_Lang_Reflect_Modifier()
	javaLang.Load_Lang_Runtime()
	javaLang.Load_Lang_Runtime_SwitchBootstraps()
	javaLang.Load_Lang_SecurityManager()
	javaLang.Load_Lang_Short()
	javaLang.Load_Lang_StackTraceELement()
	javaLang.Load_Lang_String()
	javaLang.Load_Lang_StringBuffer()
	javaLang.Load_Lang_StringBuilder()
	javaLang.Load_Lang_System()
	javaLang.Load_Lang_Thread()
	javaLang.Load_Lang_Thread_Group()
	javaLang.Load_Lang_Thread_State()
	javaLang.Load_Lang_Throwable()
	javaLang.Load_Lang_UTF16()
	javaLang.Load_Lang_Void()

	// java/lang exception and error classes
	javaLang.Load_Java_Lang_AssertionError()
	javaLang.Load_Java_Lang_Exception()
	javaLang.Load_Java_Lang_Invoke_LambdaConversionException()
	javaLang.Load_Java_Lang_Invoke_StringConcatException()
	javaLang.Load_Java_Lang_NullPointerException()
	javaLang.Load_Java_Lang_RuntimeException()
	javaLang.Load_Java_Lang_UnsupportedOperationException()

	// java/math/*
	javaMath.Load_Math_Big_Decimal()
	javaMath.Load_Math_Big_Integer()
	javaMath.Load_Math_Math_Context()
	javaMath.Load_Math_Rounding_Mode()

	// java/net/*
	javaNet.Load_Net_DatagramSocket()
	javaNet.Load_Net_Exceptions()
	javaNet.Load_Net_Http_HttpClient()
	javaNet.Load_Net_Http_HttpRequest()
	javaNet.Load_Net_Http_HttpResponse()
	javaNet.Load_Net_InetAddress()
	javaNet.Load_Net_InetSocketAddress()
	javaNet.Load_Net_ServerSocket()
	javaNet.Load_Net_Socket()
	javaNet.Load_Net_SocketAddress()
	javaNet.Load_Net_SocketOption()
	javaNet.Load_Net_URI()

	// java/nio/*
	javaNio.Load_Nio_Buffer()
	javaNio.Load_Nio_ByteBuffer()
	javaNio.Load_Nio_ByteOrder()
	javaNio.Load_Nio_CharBuffer()
	javaNio.Load_Nio_Channels_ServerSocketChannel()
	javaNio.Load_Nio_Charset_CharacterCodingException()
	javaNio.Load_Nio_Charset_Charset()
	javaNio.Load_Nio_Charset_CharsetDecoder()
	javaNio.Load_Nio_Charset_CharsetEncoder()
	javaNio.Load_Nio_Charset_CoderResult()
	javaNio.Load_Nio_Charset_CodingErrorAction()
	javaNio.Load_Nio_File_Attribute_BasicFileAttributes()
	javaNio.Load_Nio_File_Attribute_FileTime()
	javaNio.Load_Nio_File_Files()
	javaNio.Load_Nio_File_FileVisitResult()
	javaNio.Load_Nio_File_FileVisitor()
	javaNio.Load_Nio_File_SimpleFileVisitor()
	javaNio.Load_Nio_File_Path()
	javaNio.Load_Nio_File_Paths()
	javaNio.Load_Traps_Java_Nio()

	// java/security/*
	javaSecurity.Load_ECFieldAndPoint()
	javaSecurity.Load_Security_Interfaces_EC_Keys()
	javaSecurity.Load_ECParameterSpec()
	javaSecurity.Load_EllipticCurve()
	javaSecurity.Load_KeyPairGenerator()
	javaSecurity.Load_PublicAndPrivateKeys()
	javaSecurity.Load_Security()
	javaSecurity.Load_Security_Interfaces_DSA_Keys()
	javaSecurity.Load_Security_Interfaces_EC_Keys()
	javaSecurity.Load_Security_Interfaces_RSA_Keys()
	javaSecurity.Load_Security_Key()
	javaSecurity.Load_Security_SecretKey()
	javaSecurity.Load_Security_KeyPair()
	javaSecurity.Load_Security_MessageDigest()
	javaSecurity.Load_Security_Provider()
	javaSecurity.Load_Security_Provider_Service()
	javaSecurity.Load_Security_SecureRandom()
	javaSecurity.Load_Security_Signature()
	javaSecurity.Load_Security_AlgorithmParameters()
	javaSecurity.Load_Security_Spec_NamedParameterSpec()
	javaSecurity.Load_Security_Spec_AlgorithmParameterSpec()
	javaSecurity.Load_Security_Cert_Certificate()
	javaSecurity.Load_Security_Cert_X509Certificate()
	javaSecurity.Load_Security_KeyStore()

	// java/sql/*
	javaSql.Load_Traps_Java_Sql()
	javaSql.Load_Sql_SQLException()
	javaSql.Load_Sql_DriverManager()
	javaSql.Load_Sql_Connection()
	javaSql.Load_Sql_Statement()
	javaSql.Load_Sql_ResultSet()

	// java/text/*
	javaText.Load_Text_ChoiceFormat()
	javaText.Load_Text_DateFormat()
	javaText.Load_Text_DecimalFormat()
	javaText.Load_Text_ListFormat()
	javaText.Load_Text_NumberFormat()
	javaText.Load_Text_MessageFormat()
	javaText.Load_Text_SimpleDateFormat()

	// java.time/*
	javaTime.Load_Time_DayOfWeek()
	javaTime.Load_Time_Month()
	javaTime.Load_Time_Year()
	javaTime.Load_Time_LocalDate()
	javaTime.Load_Time_LocalTime()
	javaTime.Load_Time_LocalDateTime()
	javaTime.Load_Time_Duration()
	javaTime.Load_Time_Period()
	javaTime.Load_Time_Chrono_Chronology()
	javaTime.Load_Time_Chrono_ChronoLocalDate()
	javaTime.Load_Time_Chrono_ChronoLocalDateTime()
	javaTime.Load_Time_Chrono_ChronoPeriod()
	javaTime.Load_Time_Chrono_ChronoZonedDateTime()
	javaTime.Load_Time_Chrono_IsoChronology()
	javaTime.Load_Time_DateTimeException()
	javaTime.Load_Time_Format_DateTimeFormatter()
	javaTime.Load_Time_Format_DateTimeFormatterBuilder()
	javaTime.Load_Time_Format_DateTimeParseException()
	javaTime.Load_Time_Format_DecimalStyle()
	javaTime.Load_Time_Format_FormatStyle()
	javaTime.Load_Time_Format_ResolverStyle()
	javaTime.Load_Time_Format_SignStyle()
	javaTime.Load_Time_Format_TextStyle()
	javaTime.Load_Time_Temporal_TemporalAccessor()
	javaTime.Load_Time_Temporal_Temporal()
	javaTime.Load_Time_Temporal_TemporalAdjuster()
	javaTime.Load_Time_Temporal_TemporalAdjusters()
	javaTime.Load_Time_Temporal_TemporalAmount()
	javaTime.Load_Time_Temporal_TemporalUnit()
	javaTime.Load_Time_Temporal_TemporalField()
	javaTime.Load_Time_Temporal_ChronoField()
	javaTime.Load_Time_Temporal_ChronoUnit()
	javaTime.Load_Time_Temporal_TemporalQuery()
	javaTime.Load_Time_Temporal_TemporalQueries()
	javaTime.Load_Time_Temporal_UnsupportedTemporalTypeException()
	javaTime.Load_Time_Temporal_ValueRange()
	javaTime.Load_Time_ZoneOffset()
	javaTime.Load_Time_Zone_ZoneRules()
	javaTime.Load_Time_Zone_ZoneRulesException()
	javaTime.Load_Time_Zone_ZoneRulesProvider()
	javaTime.Load_Time_Zone_ZoneOffsetTransition()
	javaTime.Load_Time_ZoneId()
	javaTime.Load_Time_ZoneRegion()
	javaTime.Load_Time_Instant()
	javaTime.Load_Time_InstantSource()
	javaTime.Load_Time_OffsetDateTime()
	javaTime.Load_Time_ZonedDateTime()
	javaTime.Load_Time_Clock()

	// java/util/*
	javaUtil.Load_Util_ArrayList()
	javaUtil.Load_Util_Arrays()
	javaUtil.Load_Util_Base64()
	javaUtil.Load_Util_BitSet()
	javaUtil.Load_Util_Collection()
	javaUtil.Load_Util_Concurrent_ArrayBlockingQueue()
	javaUtil.Load_Util_Concurrent_Atomic_AtomicInteger()
	javaUtil.Load_Util_Concurrent_Atomic_Atomic_Long()
	javaUtil.Load_Util_Concurrent_Callable()
	javaUtil.Load_Util_Concurrent_CompletableFuture()
	javaUtil.Load_Util_Concurrent_CountDownLatch()
	javaUtil.Load_Util_Concurrent_CyclicBarrier()
	javaUtil.Load_Util_Concurrent_Executor()
	javaUtil.Load_Util_Concurrent_ExecutorCompletionService()
	javaUtil.Load_Util_Concurrent_ExecutorService()
	javaUtil.Load_Util_Concurrent_Executors()
	javaUtil.Load_Util_Concurrent_ForkJoinPool()
	javaUtil.Load_Util_Concurrent_ForkJoinTask()
	javaUtil.Load_Util_Concurrent_Future()
	javaUtil.Load_Util_Concurrent_Future_State()
	javaUtil.Load_Util_Concurrent_FutureTask()
	javaUtil.Load_Util_Concurrent_Hash_Map()
	javaUtil.Load_Util_Concurrent_LinkedBlockingQueue()
	javaUtil.Load_Util_Concurrent_RecursiveAction()
	javaUtil.Load_Util_Concurrent_ScheduledExecutorService()
	javaUtil.Load_Util_Concurrent_ThreadFactory()
	javaUtil.Load_Util_Concurrent_TimeUnit()
	javaUtil.Load_Util_Date()
	javaUtil.Load_Util_Function_Supplier()
	javaUtil.Load_Util_Iterator()
	javaUtil.Load_Util_List()
	javaUtil.Load_Util_ListIterator()
	javaUtil.Load_Util_Set()
	javaUtil.Load_Util_Stream_BaseStream()
	javaUtil.Load_Util_Stream_Collectors()
	javaUtil.Load_Util_Stream_DoubleStream()
	javaUtil.Load_Util_Stream_IntStream()
	javaUtil.Load_Util_Stream_LongStream()
	javaUtil.Load_Util_Stream_Stream()
	javaUtil.Load_Util_StringTokenizer()
	javaUtil.Load_Util_SequencedCollection()
	javaUtil.Load_Util_SequencedMap()
	javaUtil.Load_Util_SequencedSet()
	javaUtil.Load_Util_SortedSet()
	javaUtil.Load_Util_Hash_Map()
	javaUtil.Load_Util_Hash_Set()
	javaUtil.Load_Util_Tree_Set()
	javaUtil.Load_Util_HexFormat()
	javaUtil.Load_Util_LinkedList()
	javaUtil.Load_Util_Locale()
	javaUtil.Load_Util_LongSummaryStatistics()
	javaUtil.Load_Util_Logging_ConsoleHandler()
	javaUtil.Load_Util_Logging_FileHandler()
	javaUtil.Load_Util_Logging_Filter()
	javaUtil.Load_Util_Logging_Formatter()
	javaUtil.Load_Util_Logging_Handler()
	javaUtil.Load_Util_Logging_Level()
	javaUtil.Load_Util_Logging_Logger()
	javaUtil.Load_Util_Logging_LogManager()
	javaUtil.Load_Util_Logging_LogRecord()
	javaUtil.Load_Util_Logging_MemoryHandler()
	javaUtil.Load_Util_Logging_SimpleFormatter()
	javaUtil.Load_Util_Logging_SocketHandler()
	javaUtil.Load_Util_Logging_StreamHandler()
	javaUtil.Load_Util_Map()
	javaUtil.Load_Util_Properties()
	javaUtil.Load_Util_Objects()
	javaUtil.Load_Util_Optional()
	javaUtil.Load_Util_Random()
	javaUtil.Load_Util_Random_RandomGenerator()
	javaUtil.Load_Util_Random_RandomGeneratorFactory()
	javaUtil.Load_Util_Regex_MatchResult()
	javaUtil.Load_Util_Regex_Matcher()
	javaUtil.Load_Util_Regex_Pattern()
	javaUtil.Load_Util_Regex_PatternSyntaxException()
	javaUtil.Load_Util_ResourceBundle()
	javaUtil.Load_Util_TimeZone()
	javaUtil.Load_Util_Vector()
	javaUtil.Load_Util_Zip_Adler32()
	javaUtil.Load_Util_Zip_CheckedInputStream()
	javaUtil.Load_Util_Zip_Crc32_Crc32c()
	javaUtil.Load_Util_Zip_Deflater()
	javaUtil.Load_Util_Zip_ZipEntry()
	javaUtil.Load_Util_Zip_ZipException()
	javaUtil.Load_Util_Zip_ZipInputStream()
	javaUtil.Load_Util_Zip_ZipOutputStream()

	// javax/crypto/*
	javaxCrypto.Load_Crypto_Cipher()
	javaxCrypto.Load_Crypto_CipherInputStream()
	javaxCrypto.Load_Crypto_ExemptionMechanism()
	javaxCrypto.Load_Crypto_Interfaces_DH_Keys()
	javaxCrypto.Load_Crypto_KEM()
	javaxCrypto.Load_Crypto_KeyAgreement()
	javaxCrypto.Load_Crypto_Mac()
	javaxCrypto.Load_Crypto_SecretKeyFactory()
	javaxCrypto.Load_Crypto_Spec_DHParameterSpec()
	javaxCrypto.Load_Crypto_Spec_GCMParameterSpec()
	javaxCrypto.Load_Crypto_Spec_IvParameterSpec()
	javaxCrypto.Load_Crypto_Spec_PBEKeySpec()
	javaxCrypto.Load_Crypto_Spec_PBEParameterSpec()
	javaxCrypto.Load_Crypto_Spec_SecretKeySpec()

	// javax/net/*
	javaxNet.Load_Javax_Net_Ssl_Exceptions()
	javaxNet.Load_Javax_Net_Ssl_HandshakeCompletedListener()
	javaxNet.Load_Javax_Net_Ssl_HandshakeCompletedEvent()
	javaxNet.Load_Javax_Net_Ssl_KeyManagerFactory()
	javaxNet.Load_Javax_Net_Ssl_TrustManagerFactory()
	javaxNet.Load_Javax_Net_Ssl_SSLContext()
	javaxNet.Load_Javax_Net_Ssl_SSLSocket()
	javaxNet.Load_Javax_Net_Ssl_SSLServerSocket()

	// jdk/internal/misc/*
	jdkInternal.Load_Jdk_Internal_Misc_Unsafe()
	jdkInternal.Load_Jdk_Internal_Misc_ScopedMemoryAccess()

	// sun/misc/*
	sunMisc.Load_Sun_Misc_Unsafe()

	// sun/security/*
	sunSecurity.Load_Sun_Security_Action_GetBooleanAction()
	sunSecurity.Load_Sun_Security_Action_GetIntegerAction()
	sunSecurity.Load_Sun_Security_Action_GetLongAction()
	sunSecurity.Load_Sun_Security_Action_GetPropertyAction()
	sunSecurity.Load_Sun_Security_Jca_ProviderList()
	sunSecurity.Load_Sun_Security_Jca_Providers()
	sunSecurity.Load_Sun_Security_Util_Stubs()

	// Load diagnostic helper functions.
	misc.Load_jj()
	misc.Load_Ref_And_Type_Array()

	//	now, with the accumulated ghelpers.MethodSignatures maps, load MTable.
	loadlib(MTable, ghelpers.MethodSignatures)
	ghelpers.TestGfunctionsLoaded = true
}

// load the test gfunctions in testGfunctions.go
func LoadTestGfunctions(MTable *classloader.MT) {
	jacobinSrc.Load_TestGfunctions()
	loadlib(MTable, ghelpers.TestMethodSignatures)
	ghelpers.TestGfunctionsLoaded = true
}

func checkKey(key string) bool {
	if strings.Index(key, ".") == -1 || strings.Index(key, "(") == -1 || strings.Index(key, ")") == -1 {
		return false
	}
	if strings.HasSuffix(key, ")") {
		return false
	}
	return true
}

func loadlib(tbl *classloader.MT, libMeths map[string]ghelpers.GMeth) {
	ok := true
	for key, val := range libMeths {
		if !checkKey(key) {
			errMsg := fmt.Sprintf("loadlib: Invalid key=%s", key)
			trace.Error(errMsg)
			ok = false
		}
		gme := ghelpers.GMeth{}
		gme.ParamSlots = val.ParamSlots
		gme.GFunction = val.GFunction
		gme.NeedsContext = val.NeedsContext

		tableEntry := classloader.MTentry{
			MType: 'G',
			Meth:  gme,
		}

		// the FQN in the method table entry for Gfunctions is used only for tracing
		// so add the FQN fields only if tracing is enabled
		if globals.TraceInst {
			class, meth, params := util.ParseFQN(key)
			tableEntry.MethClass = stringPool.GetStringIndex(&class)
			tableEntry.MethName = stringPool.GetStringIndex(&meth)
			tableEntry.MethType = stringPool.GetStringIndex(&params)
		}
		classloader.AddEntry(tbl, key, tableEntry)
	}

	if !ok {
		exceptions.ThrowExNil(excNames.InternalException, "loadlib: at least one key was invalid")
	}
}
