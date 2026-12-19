package token

const (
	CharTab            = '\t'
	CharNewline        = '\n'
	CharVerticalTab    = '\v'
	CharFormFeed       = '\f'
	CharCarriageReturn = '\r'
	CharEscape         = '\x1b'
	CharSpace          = ' '
	CharBang           = '!'
	CharDoubleQuote    = '"'
	CharHash           = '#'
	CharDollar         = '$'
	CharPercent        = '%'
	CharAmpersand      = '&'
	CharSingleQuote    = '\''
	CharLeftParen      = '('
	CharRightParen     = ')'
	CharAsterisk       = '*'
	CharPlus           = '+'
	CharComma          = ','
	CharMinus          = '-'
	CharDot            = '.'
	CharSlash          = '/'
	CharColon          = ':'
	CharSemicolon      = ';'
	CharLessThan       = '<'
	CharEquals         = '='
	CharGreaterThan    = '>'
	CharQuestion       = '?'
	CharAt             = '@'
	CharLeftBracket    = '['
	CharBackslash      = '\\'
	CharRightBracket   = ']'
	CharCaret          = '^'
	CharUnderscore     = '_'
	CharBacktick       = '`'
	CharLeftBrace      = '{'
	CharVerticalBar    = '|'
	CharRightBrace     = '}'
	CharTilde          = '~'

	CharDigitZero  = '0'
	CharDigitOne   = '1'
	CharDigitTwo   = '2'
	CharDigitThree = '3'
	CharDigitFour  = '4'
	CharDigitFive  = '5'
	CharDigitSix   = '6'
	CharDigitSeven = '7'
	CharDigitEight = '8'
	CharDigitNine  = '9'
	CharUpperA     = 'A'
	CharUpperF     = 'F'
	CharUpperZ     = 'Z'
	CharLowerA     = 'a'
	CharLowerF     = 'f'
	CharLowerZ     = 'z'
)

const (
	TextOpenTag                = "<?php"
	TextShortOpenTag           = "<?"
	TextOpenTagWithEcho        = "<?="
	TextCloseTag               = "?>"
	TextShebang                = "#!"
	TextAttribute              = "#["
	TextLineComment            = "//"
	TextBlockCommentStart      = "/*"
	TextBlockCommentEnd        = "*/"
	TextHeredocStart           = "<<<"
	TextDollarOpenCurlyBraces  = "${"
	TextObjectOperator         = "->"
	TextNullsafeObjectOperator = "?->"
	TextEllipsis               = "..."
	TextBooleanAnd             = "&&"
	TextAndEqual               = "&="
	TextIsNotEqualAlternative  = "<>"
	TextCRLF                   = "\r\n"
	TextPathSeparator          = "/"
	TextCurrentDir             = "."
	TextParentDir              = ".."
	TextSourceExtension        = ".php"
	TextHaltCompiler           = "__halt_compiler"
	TextDie                    = "die"
	TextRealCast               = "real"
	TextDoubleColon            = "::"
	TextClass                  = "class"
)

const (
	TextSelf     = "self"
	TextParent   = "parent"
	TextStatic   = "static"
	TextNull     = "null"
	TextTrue     = "true"
	TextFalse    = "false"
	TextBool     = "bool"
	TextInt      = "int"
	TextFloat    = "float"
	TextString   = "string"
	TextArray    = "array"
	TextIterable = "iterable"
	TextCallable = "callable"
	TextObject   = "object"
	TextMixed    = "mixed"
	TextVoid     = "void"
	TextNever    = "never"
)
