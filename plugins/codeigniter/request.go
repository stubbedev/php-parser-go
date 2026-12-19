package codeigniter

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	getGetMethod     = "getGet"
	getPostMethod    = "getPost"
	getCookieMethod  = "getCookie"
	getPostGetMethod = "getPostGet"
	getGetPostMethod = "getGetPost"
	getServerMethod  = "getServer"
	serverTime       = "REQUEST_TIME"
	serverTimeFloat  = "REQUEST_TIME_FLOAT"
	serverArgv       = "argv"
	serverArgc       = "argc"
	indexArg         = 0
	filterArg        = 1
)

func requestReturns() []returnExtension {
	return []returnExtension{
		{[]analyzer.Callee{
			{Class: classIncomingRequest, Name: getGetMethod},
			{Class: classIncomingRequest, Name: getPostMethod},
			{Class: classIncomingRequest, Name: getCookieMethod},
			{Class: classIncomingRequest, Name: getPostGetMethod},
			{Class: classIncomingRequest, Name: getGetPostMethod},
		}, input},
		{[]analyzer.Callee{{Class: classRequest, Name: getServerMethod}}, server},
	}
}

var serverItems = map[string]func(a *types.Arena) types.Type{
	serverTime:      (*types.Arena).Int,
	serverTimeFloat: (*types.Arena).Float,
	serverArgc:      (*types.Arena).Int,
	serverArgv:      func(a *types.Arena) types.Type { return a.List(a.String(0), types.MaybeEmpty) },
}

func filtered(c analyzer.Call) bool {
	return len(c.Args) > filterArg && c.Args[filterArg].Kind() != types.KindNull
}

func whole(c analyzer.Call) bool {
	return len(c.Args) == 0 || c.Args[indexArg].Kind() == types.KindNull
}

func keyed(a *types.Arena) types.Type {
	return a.Array(a.String(0), a.Mixed(types.MixedAny), types.MaybeEmpty)
}

func input(c analyzer.Call) (types.Type, bool) {
	a := c.Arena
	switch {
	case filtered(c):
		return types.Type{}, false
	case whole(c):
		return keyed(a), true
	}
	switch c.Args[indexArg].Kind() {
	case types.KindArray, types.KindList, types.KindShape:
		return keyed(a), true
	case types.KindString, types.KindStringLit:
		return a.Union(a.Array(a.ArrayKey(), a.Mixed(types.MixedAny), types.MaybeEmpty), a.String(0), a.Null()), true
	}
	return types.Type{}, false
}

func server(c analyzer.Call) (types.Type, bool) {
	a := c.Arena
	switch {
	case filtered(c):
		return types.Type{}, false
	case whole(c):
		return keyed(a), true
	}
	index := c.Args[indexArg]
	if index.Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	if of, ok := serverItems[index.Literal()]; ok {
		return a.Union(of(a), a.Null()), true
	}
	return a.Union(a.String(0), a.Null()), true
}
