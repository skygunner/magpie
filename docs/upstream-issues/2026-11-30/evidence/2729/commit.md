d6c06f1d64dc27bb0f3a9b79b8a220753d62e662
d165cca2acba98aa26ce278cd03c38e12dda3dd0
gateway: route DeepSeek flash searches to a working API (#2729)

Port a8de723e onto d165cca2: DeepSeek Responses runs native web_search only for deepseek-v4-pro. For flash, use magpie search, or translate to its Anthropic API when both APIs are available. DeepSeek Search API is already upstream.

With baseline search.go restored, TestDeepSeekFlashGetsMagpieSearch failed with zero searches and TestDeepSeekFlashSearchTranslatesToAnthropic failed because the request went to /v1/responses. Both pass with the fix; TestDeepSeekSearchesOnResponses and TestZhipuSearchesOnResponses pass too. gofmt and git diff --check are clean.

Full package and suite tests were not run as requested. No real DeepSeek key was used; the protocol tests use local fake servers.

