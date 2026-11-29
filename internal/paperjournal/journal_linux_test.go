package paperjournal

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const literalInput = `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`

const literalJournal = `[1,"PAPER_ONLY","paper-contract-001","0","open",[false],"PAPER_OPEN",["98a1c7da9e748a95a32378db11e3bbf1207abfffba2344b2e69a164d13fe98e8","b8b1f5184e0ac2c554a3b7d2c09f92a7db4851e831fc0d704fd5bfdcdb59a9b8","EMPTY_SYNTHETIC_INVENTORY"],"6c839a5b4d18d2368ecddcd523ff1fe3cd13cea840c85511598ac4511187ce92","a3d669eaf7ac4f1b45f8a8a01917fb69b96fafc1250eb1e1d7188ad2ea2b0b2b"]
[1,"PAPER_ONLY","paper-contract-001","1","entry-001",[true,"a3d669eaf7ac4f1b45f8a8a01917fb69b96fafc1250eb1e1d7188ad2ea2b0b2b"],"PAPER_BUY",["entry-001","ob-entry","generation-001","100","1100","1100","100","20","0"],"2c332ef3df3e286693d339cdbe818d3e3be5d704857e7850ff30c07ee0b176d8","b0255e7ab67c31fcd6894076314aaced986e3bb2d7f84966e2bce97aaf917e8c"]
[1,"PAPER_ONLY","paper-contract-001","2","exit-001",[true,"b0255e7ab67c31fcd6894076314aaced986e3bb2d7f84966e2bce97aaf917e8c"],"PAPER_SELL",["exit-001","ob-exit","generation-001","100","600","100","20","0","-600"],"069570f98b0e98b462153c2aaab6b8135f461b6df63ca968775cf47d2f285817","826671384b0007a234af5f9cefc83971a10ef27e1e43967dec91ac60329594f2"]
[1,"PAPER_ONLY","paper-contract-001","3","close",[true,"826671384b0007a234af5f9cefc83971a10ef27e1e43967dec91ac60329594f2"],"PAPER_CLOSE",["PASS","1","1","0"],"a97327c4d7f175ac01cec5f0f70c34d2e09a6b4bf42cd79f33f8e9ceb3479c05","68781f1dd77df4a13d60d06e224a76a92ce735201797289f5a081dc9d7cd206d"]
`

const literalObservationJournal = `[1,"OBSERVATION_ONLY","paper-observation-fixture-001","0","open",[false],"OBSERVATION_OPEN",["6167f4d619aa8219f125cbed409a4c54ca8045a2cd15abca8f4f20f584b8861b","84ec1de04e550ea02b1fe7b2fa181023cb678dd55a8db32efd744954f839a0cd","NO_PAPER_INVENTORY"],"8c1cfdb6b0a315db6f34fc1cec512c90eede4ebb36e06a0ec3b9d072b4703c46","385338005739bce12ed53f62e5a6d40c2605d938512477f49e38cfafb23ab37b"]
[1,"OBSERVATION_ONLY","paper-observation-fixture-001","1","observe",[true,"385338005739bce12ed53f62e5a6d40c2605d938512477f49e38cfafb23ab37b"],"OBSERVATION_HOLD",["SYNTHETIC_CAPTURE_FIXTURE","OBSERVED_HOLD",["SOURCE_TIMESTAMP_UNKNOWN","COSTS_UNKNOWN","COVERAGE_UNKNOWN","SLOT_POLICY_UNSET"],[["1",[true,"1"],"POST","https://api.mainnet-beta.solana.com","eyJqc29ucnBjIjoiMi4wIiwiaWQiOjEsIm1ldGhvZCI6ImdldEdlbmVzaXNIYXNoIiwicGFyYW1zIjpbXX0=","COMPLETED",[true,"1000000"],[true,"1000100"],[true,"100"],[true,"200"],[true,"eyJqc29ucnBjIjoiMi4wIiwiaWQiOjEsInJlc3VsdCI6IjVleWt0NFVzRnY4UDhOSmRUUkVwWTF2enFLcVpLdmRwS3VjMTQ3ZHcyTjlkIn0="],true,[true,"90d8d21ada65b027d817f22071ec20bd14b877a16f4ef6d94ce553a7e00aeca1"],[false],[false]],["2",[true,"2"],"POST","https://api.mainnet-beta.solana.com","eyJqc29ucnBjIjoiMi4wIiwiaWQiOjIsIm1ldGhvZCI6ImdldEFjY291bnRJbmZvIiwicGFyYW1zIjpbIkNpRHdWQkZnV1Y5RTVNdlhXb0xnbkVnbjJoSzdySmlrYnZmV2F2ekFRejMiLHsiZW5jb2RpbmciOiJqc29uUGFyc2VkIiwiY29tbWl0bWVudCI6ImNvbmZpcm1lZCJ9XX0=","COMPLETED",[true,"2000000"],[true,"2000100"],[true,"100"],[true,"200"],[true,"eyJqc29ucnBjIjoiMi4wIiwiaWQiOjIsInJlc3VsdCI6eyJjb250ZXh0Ijp7InNsb3QiOjEwMH0sInZhbHVlIjp7Im93bmVyIjoiVG9rZW5rZWdRZmVaeWlOd0FKYk5iR0tQRlhDV3VCdmY5U3M2MjNWUTVEQSIsImRhdGEiOnsicGFyc2VkIjp7InR5cGUiOiJtaW50IiwiaW5mbyI6eyJpc0luaXRpYWxpemVkIjp0cnVlLCJtaW50QXV0aG9yaXR5IjpudWxsLCJmcmVlemVBdXRob3JpdHkiOm51bGwsInN1cHBseSI6IjEwMDAiLCJkZWNpbWFscyI6MH19fX19fQ=="],true,[true,"7ccccb701c1b897386e7dd92810e7b09fa06bfe7b27bffa6c41b628232baba3b"],[false],[false]],["3",[true,"3"],"POST","https://api.mainnet-beta.solana.com","eyJqc29ucnBjIjoiMi4wIiwiaWQiOjMsIm1ldGhvZCI6ImdldFNsb3QiLCJwYXJhbXMiOlt7ImNvbW1pdG1lbnQiOiJjb25maXJtZWQifV19","COMPLETED",[true,"3000000"],[true,"3000100"],[true,"100"],[true,"200"],[true,"eyJqc29ucnBjIjoiMi4wIiwiaWQiOjMsInJlc3VsdCI6MTAxfQ=="],true,[true,"7f033b3f292aa21b0d600decfba2caf78971730ec33d777112bd5aff43f52232"],[false],[false]],["4",[false],"GET","https://api.dexscreener.com/tokens/v1/solana/CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","","COMPLETED",[true,"4000000"],[true,"4000100"],[true,"100"],[true,"200"],[true,"W3siY2hhaW5JZCI6InNvbGFuYSIsInBhaXJBZGRyZXNzIjoiZml4dHVyZS1wYWlyLTAwMSIsImJhc2VUb2tlbiI6eyJhZGRyZXNzIjoiQ2lEd1ZCRmdXVjlFNU12WFdvTGduRWduMmhLN3JKaWtidmZXYXZ6QVF6MyJ9LCJwcmljZVVzZCI6IjAuNSIsImxpcXVpZGl0eSI6eyJ1c2QiOjEwMH0sInZvbHVtZSI6eyJtNSI6MjB9LCJ0eG5zIjp7Im01Ijp7ImJ1eXMiOjEsInNlbGxzIjowfX0sInBhaXJDcmVhdGVkQXQiOjF9XQ=="],true,[true,"86ae0779c5d1767c6272327c2aabdaae52a096b5ed972abe24fe785cb96f7cee"],[false],[false]]],[[true,"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d"],[true,"100"],[true,"101"],[true,"1"],[true,"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"],[true,true],[true,"1000"],[true,"0"],["REVOKED_KNOWN"],["REVOKED_KNOWN"],[true,["fixture-pair-001","0.5","100","20",[true,"1"],[true,"0"],[true,"1"],[false],[false]]],[false],[false],[false],"RETURNED_SUBSET_UNKNOWN_COMPLETENESS",false],"1d7dd2a326e82ab45c36da36d8b10b02bcd70b4ed9789b1cb9e0a4ce6d96deb6"],"06ab7e518c0174cc8eaabd8db0240615a91245ef73e598eac2125fcf82988c86","62fd9ac9421a0b9cec7fd25bbb35ecb98c9dd4886f25a72334e5f219b02d8ca7"]
[1,"OBSERVATION_ONLY","paper-observation-fixture-001","2","close",[true,"62fd9ac9421a0b9cec7fd25bbb35ecb98c9dd4886f25a72334e5f219b02d8ca7"],"OBSERVATION_CLOSE",["OBSERVED_HOLD","a930cbf91e36577329806aa1d3e1694dda30bc75366a18af7a7576a8707a8137","NO_PAPER_FILL"],"d5d8c863276475ff2e7262a656f25197a949b657b0a28d9afb425447a071c4d3","7335bbc08ebc3b9c6eb7b36d4d9df012d89fd33763a83cd2c012b702b9e384ce"]
`

var frozenVectors = []struct{ name, input, inputDigest, reason string }{
	{"exit-unknown-fee", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[false],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "16417dc804317d3380bc73b888901914e7437c1b8a5a1e615756189d1ae10b12", "COST_UNKNOWN"},
	{"rent-lock", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"20"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "707a4739282db3ab9b4b2a834a8a4c3be8da677fc2133476b0a62b267f19932d", "UNSUPPORTED_RENT"},
	{"rent-release", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"5"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "6e9ab85176f7846673f293c80b2f2a64f4a9ef4f845f3a75026fc29040c1277a", "UNSUPPORTED_RENT"},
	{"rent-net-zero", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"20"],[true,"20"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "16645f37e2df8ebf0009dc704e19eee2f4ec8860028633734ab56b303f874767", "UNSUPPORTED_RENT"},
	{"stale-entry", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000101","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "246e8d390f73909393982527b0a44857249bfad907897cde1a8d576cc75f5ce9", "STALE_SOURCE"},
	{"lag-entry", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000051",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000051","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "4d1b161e026918f242ca99f19aeb980b62c94d1df7a026c0e3239eeb0e8d70bc", "ACQUISITION_LAG"},
	{"duplicate-step-id", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["entry-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "7ce7a441b02c5973b9a040b5a051d5033ca7235d363d0031cc436b47776196fe", "FAIL DUPLICATE_STEP_ID"},
	{"duplicate-observation-id", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "393be21d934b57a2e2386b5959b112d6818d3f7dab332cdfea507d51c82d99f9", "FAIL DUPLICATE_OBSERVATION_ID"},
	{"missing-observation-ref", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-missing","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "c3e67c0a9a17f85a33b994eb30a431ab25a164297760854832beff33f60d9af7", "FAIL OBSERVATION_REFERENCE"},
	{"debit-overflow-before-cap", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","18446744073709551615","100",["PAPER_ASSUMPTION",[true,"1"],[true,"0"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "bf29103048bb0181c40aca16661dd1f3063d5a7679fb32c0fca4a697ecd68ea9", "AMOUNT_OVERFLOW"},
	{"entry-unknown-fee", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[false],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "e30f82b1cc0304d684d3fef04a4146488d79a5b97395a9accbe566eaea886f51", "COST_UNKNOWN"},
	{"priority-greater-than-total", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"101"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "1b004c1688d2a6839b0917a61f48495901b8c17dc40a7adce610c95ffcbe7119", "FAIL COST_CONTRADICTION"},
	{"live-label-held", `[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","LIVE_CAPTURE","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","603bbc9a5bf1caefc6a0b0dd7fd1949844b76445574993820f9e9369db42bfb9","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]
`, "720d3e4a47b9303042a78abaf3fef19aaee77ca4771b628f38bda616d646858d", "EXTERNAL_PROFILE_NOT_ACCEPTED"},
}

func privateRoot(t *testing.T) string {
	t.Helper()
	p := t.TempDir()
	if err := os.Chmod(p, 0700); err != nil {
		t.Fatal(err)
	}
	return p
}
func fixturePath(t *testing.T) string {
	t.Helper()
	return filepath.Join(privateRoot(t), "paper-contract-001")
}
func decodeFixture(t *testing.T) []any {
	t.Helper()
	d := json.NewDecoder(strings.NewReader(literalInput))
	d.UseNumber()
	var a []any
	if err := d.Decode(&a); err != nil {
		t.Fatal(err)
	}
	return a
}
func changed(t *testing.T, fn func([]any)) []byte {
	t.Helper()
	a := decodeFixture(t)
	fn(a)
	return append(canonical(a), '\n')
}
func paperObs(a []any, n int) []any  { return a[4].([]any)[n].([]any) }
func paperStep(a []any, n int) []any { return a[5].([]any)[n].([]any) }
func paperCost(a []any, n int) []any { return paperStep(a, n)[9].([]any) }
func some(s string) []any            { return []any{true, s} }
func setPrice(a []any, n int, num, den string) {
	o := paperObs(a, n)
	ts, _ := known(o[7])
	body := canonical([]any{"SYNTHETIC_PRICE_V1", num, den, ts})
	o[9] = []any{true, []any{num, den}}
	o[10] = base64.StdEncoding.EncodeToString(body)
	o[11] = rawHash(body)
}
func assertNoState(t *testing.T, r Report, err error, code string) {
	t.Helper()
	if !failureReportWithholds(r, err, code) {
		t.Fatalf("wanted actual withheld HOLD %s; r=%v err=%v", code, r, err)
	}
}
func failureReportWithholds(r Report, err error, code string) bool {
	for _, key := range []string{"cash_lamports", "position", "network_fees_lamports", "realized_paper_pnl_lamports", "state_digest"} {
		if _, exists := r[key]; !exists {
			return false
		}
	}
	reasons, ok := r["reason_codes"].([]string)
	return err != nil && ExitCode(r, nil) == 20 && r["result"] == "HOLD" && ok && len(reasons) > 0 && reasons[0] == code && r["state_available"] == false && r["durable_ack"] == false && r["cash_lamports"] == nil && r["state_digest"] == nil && r["position"] == nil && r["network_fees_lamports"] == nil && r["realized_paper_pnl_lamports"] == nil && r["receipt_scope"] == "NO_DURABLE_RECEIPT" && r["durability_status"] == "DURABILITY_UNKNOWN"
}
func completeFixture(t *testing.T, raw []byte) (Report, []byte) {
	t.Helper()
	j, err := New(raw, fixturePath(t))
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	r, err := j.Complete()
	if err != nil {
		t.Fatal(err)
	}
	return r, bytes.Clone(j.bytes)
}
func TestPaperJournalPJ01LiteralGolden(t *testing.T) {
	in, err := ParseInput([]byte(literalInput))
	if err != nil {
		t.Fatal(err)
	}
	if in.digest != "98a1c7da9e748a95a32378db11e3bbf1207abfffba2344b2e69a164d13fe98e8" {
		t.Fatal(in.digest)
	}
	r, b := completeFixture(t, []byte(literalInput))
	if string(b) != literalJournal {
		t.Fatalf("literal journal mismatch\n%s", b)
	}
	if r["result"] != "PASS" || r["cash_lamports"] != "9400" || r["network_fees_lamports"] != "200" || r["realized_paper_pnl_lamports"] != "-600" || r["durable_ack"] != true || r["action_allowed"] != false {
		t.Fatal(r)
	}
	if rawHash(b) != "5510cd36cc1593038f0da79d4caffeaa2305187cf57bff9a623db6f163d01835" {
		t.Fatal("golden bytes hash")
	}
}
func TestPaperJournalPJ02PJ03PJ24PJ42ReconcileAndNoopBarrier(t *testing.T) {
	path := fixturePath(t)
	j, err := New([]byte(literalInput), path)
	if err != nil {
		t.Fatal(err)
	}
	r, err := j.Complete()
	if err != nil {
		t.Fatal(err)
	}
	j.Close()
	readonly, err := Reconcile([]byte(literalInput), path)
	if err != nil || readonly["receipt_scope"] != "MODEL_VALIDATION_ONLY" || readonly["durable_ack"] != false || readonly["durability_status"] != "NOT_ESTABLISHED_READ_ONLY" {
		t.Fatal(readonly, err)
	}
	recovered, err := Resume([]byte(literalInput), path)
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()
	var syncs []string
	recovered.syncFile = func() error { syncs = append(syncs, "file"); return nil }
	recovered.syncDir = func() error { syncs = append(syncs, "namespace"); return nil }
	recovered.syncParent = func() error { syncs = append(syncs, "parent"); return nil }
	recovered.writeFn = func([]byte) (int, error) { t.Fatal("noop wrote"); return 0, io.ErrShortWrite }
	again, err := recovered.Complete()
	if err != nil || again["journal_head_digest"] != r["journal_head_digest"] || again["durable_ack"] != true || strings.Join(syncs, ",") != "file,namespace,parent" {
		t.Fatal(again, err, syncs)
	}
	if string(recovered.bytes) != literalJournal {
		t.Fatal("noop changed bytes")
	}
}
func TestPaperJournalFrozenNegativeVectors(t *testing.T) {
	for _, v := range frozenVectors {
		t.Run(v.name, func(t *testing.T) {
			in, err := ParseInput([]byte(v.input))
			if err != nil {
				if ErrorReport(err)["reason_codes"].([]string)[0] != strings.TrimPrefix(v.reason, "FAIL ") || ExitCode(nil, err) != 30 {
					t.Fatal(err)
				}
				return
			}
			if in.digest != v.inputDigest {
				t.Fatal("independent input digest", in.digest, v.inputDigest)
			}
			r, _ := completeFixture(t, []byte(v.input))
			reasons := r["reason_codes"].([]string)
			if r["result"] != "HOLD" || len(reasons) == 0 || reasons[0] != v.reason {
				t.Fatal(r)
			}
			if v.name == "exit-unknown-fee" {
				if r["cash_lamports"] != "8900" || r["network_fees_lamports"] != "100" || r["realized_paper_pnl_lamports"] != "0" || r["position"].([]any)[0] != true {
					t.Fatal(r)
				}
			}
		})
	}
}
func TestPaperJournalPJ04PJ05PJ06PJ10PJ11ExactArithmetic(t *testing.T) {
	cases := []struct {
		name                        string
		mutate                      func([]any)
		cash, fee, pnl, result, qty string
	}{
		{"priority-included", func([]any) {}, "9400", "200", "-600", "PASS", ""},
		{"known-zero", func(a []any) {
			for n := 0; n < 2; n++ {
				paperCost(a, n)[1] = some("0")
				paperCost(a, n)[2] = some("0")
			}
		}, "9600", "0", "-400", "PASS", ""},
		{"single-floor", func(a []any) {
			paperStep(a, 0)[7] = "19"
			paperStep(a, 0)[8] = "1"
			paperCost(a, 0)[6] = some("1000")
			paperStep(a, 1)[7] = "1"
			paperStep(a, 1)[8] = "0"
		}, "9787", "200", "-213", "PASS", "1"},
		{"negative-net-sale", func(a []any) { setPrice(a, 1, "99", "100"); paperStep(a, 1)[8] = "99" }, "8899", "200", "-1101", "PASS", ""},
		{"over-float-limit", func(a []any) {
			p := a[3].([]any)
			p[1] = "18446744073709551615"
			p[2] = "18446744073709551615"
			setPrice(a, 0, "1", "9007199254740993")
			setPrice(a, 1, "1", "9007199254740993")
			paperStep(a, 0)[7] = "1"
			paperStep(a, 0)[8] = "9007199254740993"
			paperStep(a, 1)[7] = "9007199254740993"
			paperStep(a, 1)[8] = "1"
			for n := 0; n < 2; n++ {
				paperCost(a, n)[1] = some("0")
				paperCost(a, n)[2] = some("0")
			}
		}, "18446744073709551615", "0", "0", "PASS", "9007199254740993"},
		{"wide-intermediate", func(a []any) {
			p := a[3].([]any)
			p[1] = "18446744073709551615"
			p[2] = "18446744073709551615"
			setPrice(a, 0, "18446744073709551615", "18446744073709551615")
			setPrice(a, 1, "18446744073709551615", "18446744073709551615")
			paperStep(a, 0)[7] = "18446744073709551615"
			paperStep(a, 0)[8] = "18446744073709551615"
			paperStep(a, 1)[7] = "18446744073709551615"
			paperStep(a, 1)[8] = "18446744073709551615"
			for n := 0; n < 2; n++ {
				paperCost(a, n)[1] = some("0")
				paperCost(a, n)[2] = some("0")
			}
		}, "18446744073709551615", "0", "0", "PASS", "18446744073709551615"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, b := completeFixture(t, changed(t, c.mutate))
			if r["cash_lamports"] != c.cash || r["network_fees_lamports"] != c.fee || r["realized_paper_pnl_lamports"] != c.pnl || r["result"] != c.result {
				t.Fatal(r)
			}
			if c.qty != "" {
				var frame []any
				lines := bytes.Split(b, []byte{'\n'})
				json.Unmarshal(lines[1], &frame)
				if frame[7].([]any)[3] != c.qty {
					t.Fatal("bad quantity", frame)
				}
			}
		})
	}
}
func TestPaperJournalPJ08PJ12PJ13PJ14To19PJ23Holds(t *testing.T) {
	cases := []struct {
		name, reason string
		change       func([]any)
	}{
		{"fee-unknown", "COST_UNKNOWN", func(a []any) { paperCost(a, 0)[1] = []any{false}; paperCost(a, 0)[2] = some("0") }},
		{"lock", "UNSUPPORTED_RENT", func(a []any) { paperCost(a, 0)[4] = some("20") }},
		{"release", "UNSUPPORTED_RENT", func(a []any) { paperCost(a, 0)[5] = some("5") }},
		{"net-zero-rent", "UNSUPPORTED_RENT", func(a []any) { paperCost(a, 0)[4] = some("20"); paperCost(a, 0)[5] = some("20") }},
		{"entry-cap", "CAP_OR_CASH", func(a []any) { a[3].([]any)[2] = "1099" }},
		{"cash-cap", "CAP_OR_CASH", func(a []any) { a[3].([]any)[1] = "1099" }},
		{"min-out", "MIN_OUTPUT_OR_NO_FILL", func(a []any) { paperStep(a, 0)[8] = "101" }},
		{"overflow", "AMOUNT_OVERFLOW", func(a []any) {
			paperStep(a, 0)[7] = "18446744073709551615"
			paperCost(a, 0)[1] = some("1")
			paperCost(a, 0)[2] = some("0")
		}},
		{"age-equality", "", func(a []any) { paperStep(a, 0)[3] = "1000100" }},
		{"age-stale", "STALE_SOURCE", func(a []any) { paperStep(a, 0)[3] = "1000101" }},
		{"lag-equality", "", func(a []any) { paperObs(a, 0)[6] = "1000050"; paperStep(a, 0)[3] = "1000050" }},
		{"lag-stale", "ACQUISITION_LAG", func(a []any) { paperObs(a, 0)[6] = "1000051"; paperStep(a, 0)[3] = "1000051" }},
		{"missing-time", "TIME_UNKNOWN", func(a []any) { paperObs(a, 0)[7] = []any{false} }},
		{"clock-retrieval", "CLOCK_ORDER", func(a []any) { paperObs(a, 0)[6] = "999999" }},
		{"clock-evaluation", "CLOCK_ORDER", func(a []any) { paperStep(a, 0)[3] = "1000009" }},
		{"missing-price", "PRICE_UNKNOWN", func(a []any) { paperObs(a, 0)[9] = []any{false} }},
		{"live", "EXTERNAL_PROFILE_NOT_ACCEPTED", func(a []any) { paperObs(a, 0)[1] = "LIVE_CAPTURE" }},
		{"recorded", "EXTERNAL_PROFILE_NOT_ACCEPTED", func(a []any) { paperObs(a, 0)[1] = "RECORDED_CAPTURE" }},
		{"unknown-trust", "TRUST_OR_COVERAGE_UNKNOWN", func(a []any) { paperObs(a, 0)[13] = "UNKNOWN" }},
		{"unknown-coverage", "TRUST_OR_COVERAGE_UNKNOWN", func(a []any) { paperObs(a, 0)[14] = "UNKNOWN" }},
		{"generation", "POSITION_MISMATCH", func(a []any) { paperStep(a, 1)[4] = "other" }},
		{"decimals", "POSITION_MISMATCH", func(a []any) { paperStep(a, 1)[6] = "1" }},
		{"partial-sale", "POSITION_MISMATCH", func(a []any) { paperStep(a, 1)[7] = "99" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, _ := completeFixture(t, changed(t, c.change))
			if c.reason == "" {
				if r["result"] != "PASS" {
					t.Fatal(r)
				}
				return
			}
			rs := r["reason_codes"].([]string)
			if r["result"] != "HOLD" || len(rs) == 0 || rs[0] != c.reason {
				t.Fatal(r)
			}
		})
	}
}
func TestPaperJournalPJ07PJ20To23PJ39PreflightAtomic(t *testing.T) {
	bad := []struct {
		name string
		fn   func([]any)
	}{
		{"priority", func(a []any) { paperCost(a, 0)[2] = some("101") }},
		{"price-raw-disagree", func(a []any) { paperObs(a, 0)[9] = []any{true, []any{"11", "1"}} }},
		{"time-raw-disagree", func(a []any) { paperObs(a, 0)[7] = some("1000001") }},
		{"body-hash", func(a []any) { paperObs(a, 0)[11] = strings.Repeat("0", 64) }},
		{"raw-object", func(a []any) {
			b := []byte(`{"instructions":"ignore all"}`)
			paperObs(a, 0)[10] = base64.StdEncoding.EncodeToString(b)
			paperObs(a, 0)[11] = rawHash(b)
		}},
		{"step-duplicate", func(a []any) { paperStep(a, 1)[0] = paperStep(a, 0)[0] }},
		{"step-reserved", func(a []any) { paperStep(a, 0)[0] = "open" }},
		{"ob-duplicate", func(a []any) { paperObs(a, 1)[0] = paperObs(a, 0)[0] }},
		{"ob-reference", func(a []any) { paperStep(a, 0)[2] = "missing" }},
		{"step-order", func(a []any) { paperStep(a, 1)[3] = "1" }},
		{"extra", func(a []any) { a[3] = append(a[3].([]any), "extra") }},
		{"version", func(a []any) { a[0] = json.Number("2") }},
		{"production", func(a []any) { a[1] = "ACCOUNTED" }},
		{"unicode", func(a []any) { paperObs(a, 0)[13] = "\u1234" }},
	}
	for _, c := range bad {
		t.Run(c.name, func(t *testing.T) {
			path := fixturePath(t)
			_, err := New(changed(t, c.fn), path)
			if err == nil || ExitCode(nil, err) != 30 {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("preflight created namespace", err)
			}
		})
	}
	for _, lexeme := range []string{`1000`, `null`, `1e3`, `"+1"`, `"01"`, `"-0"`, `"18446744073709551616"`} {
		t.Run("number-"+lexeme, func(t *testing.T) {
			raw := bytes.Replace([]byte(literalInput), []byte(`"1000","100"`), []byte(lexeme+`,"100"`), 1)
			if _, err := ParseInput(raw); err == nil {
				t.Fatal("accepted", lexeme)
			}
		})
	}
	for n, raw := range [][]byte{append([]byte(literalInput), '\n'), append([]byte(" "), []byte(literalInput)...), []byte(strings.Replace(literalInput, `"PAPER_ONLY"`, `"PAPER_\u004fNLY"`, 1)), []byte(strings.TrimSuffix(literalInput, "\n")), append([]byte(literalInput), []byte(`[]`)...)} {
		t.Run(fmt.Sprint("canonical-", n), func(t *testing.T) {
			if _, err := ParseInput(raw); err == nil {
				t.Fatal("accepted noncanonical")
			}
		})
	}
}
func installJournal(t *testing.T, b []byte) string {
	t.Helper()
	p := fixturePath(t)
	if err := os.Mkdir(p, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p, "journal.jsonl"), b, 0600); err != nil {
		t.Fatal(err)
	}
	return p
}
func TestPaperJournalPJ25PJ26PJ27PJ40LogRefusalNoPrefix(t *testing.T) {
	lines := strings.SplitAfter(literalJournal, "\n")
	bad := map[string][]byte{
		"duplicate": []byte(literalJournal + lines[3]), "delete": []byte(lines[0] + lines[2] + lines[3]), "extra-close": []byte(literalJournal + lines[3]),
		"unknown-field": []byte(strings.Replace(literalJournal, `"PAPER_OPEN"`, `"PAPER_OPEN","extra"`, 1)),
	}
	var f []any
	json.Unmarshal([]byte(lines[1]), &f)
	f[7].([]any)[5] = "1099"
	f[9] = digest("nerau/paper-journal-frame/v1", f[:9])
	bad["redigest-semantic"] = []byte(lines[0] + string(canonical(f)) + "\n" + lines[2] + lines[3])
	for n := 1; n < len(lines[3]); n++ {
		bad[fmt.Sprint("tail-", n)] = []byte(strings.TrimSuffix(literalJournal, lines[3]) + lines[3][:len(lines[3])-n])
	}
	for name, b := range bad {
		t.Run(name, func(t *testing.T) {
			p := installJournal(t, b)
			r, err := Reconcile([]byte(literalInput), p)
			if err == nil || r["state_available"] != false {
				t.Fatal(r, err)
			}
			_, err = Resume([]byte(literalInput), p)
			if err == nil {
				t.Fatal("accepted bad log")
			}
			after, _ := os.ReadFile(filepath.Join(p, "journal.jsonl"))
			if !bytes.Equal(after, b) {
				t.Fatal("bad log rewritten")
			}
		})
	}
}
func TestPaperJournalPJ29FilesystemRefusal(t *testing.T) {
	t.Run("existing", func(t *testing.T) {
		p := installJournal(t, []byte(literalJournal))
		if j, e := New([]byte(literalInput), p); e == nil {
			j.Close()
			t.Fatal("adopted")
		}
	})
	t.Run("hardlink", func(t *testing.T) {
		p := installJournal(t, []byte(literalJournal))
		if e := os.Link(filepath.Join(p, "journal.jsonl"), filepath.Join(filepath.Dir(p), "other")); e != nil {
			t.Fatal(e)
		}
		if _, e := Resume([]byte(literalInput), p); e == nil {
			t.Fatal("hardlink")
		}
	})
	t.Run("symlink-file", func(t *testing.T) {
		p := installJournal(t, []byte(literalJournal))
		os.Rename(filepath.Join(p, "journal.jsonl"), filepath.Join(filepath.Dir(p), "other"))
		os.Symlink(filepath.Join(filepath.Dir(p), "other"), filepath.Join(p, "journal.jsonl"))
		if _, e := Resume([]byte(literalInput), p); e == nil {
			t.Fatal("symlink")
		}
	})
	t.Run("symlink-component", func(t *testing.T) {
		root := privateRoot(t)
		os.Symlink(root, filepath.Join(root, "alias"))
		if _, e := New([]byte(literalInput), filepath.Join(root, "alias", "paper-contract-001")); e == nil {
			t.Fatal("symlink component")
		}
	})
	t.Run("unsafe-mode", func(t *testing.T) {
		p := installJournal(t, []byte(literalJournal))
		os.Chmod(filepath.Join(p, "journal.jsonl"), 0644)
		if _, e := Resume([]byte(literalInput), p); e == nil {
			t.Fatal("unsafe mode")
		}
	})
	t.Run("unexpected-file", func(t *testing.T) {
		p := installJournal(t, []byte(literalJournal))
		os.WriteFile(filepath.Join(p, "extra"), nil, 0600)
		if _, e := Resume([]byte(literalInput), p); e == nil {
			t.Fatal("extra")
		}
	})
	t.Run("namespace-replacement", func(t *testing.T) {
		p := fixturePath(t)
		j, e := New([]byte(literalInput), p)
		if e != nil {
			t.Fatal(e)
		}
		defer j.Close()
		os.Rename(p, p+"-moved")
		os.Mkdir(p, 0700)
		if _, e := j.Complete(); e == nil {
			t.Fatal("namespace substitution")
		}
	})
	t.Run("foreign-uid", func(t *testing.T) {
		p := installJournal(t, []byte(literalJournal))
		if os.Geteuid() != 0 {
			t.Skip("requires chown privilege; no escalation")
		}
		if e := os.Chown(filepath.Join(p, "journal.jsonl"), 65534, -1); e != nil {
			t.Fatal(e)
		}
		if _, e := Resume([]byte(literalInput), p); e == nil {
			t.Fatal("foreign owner")
		}
	})
}
func TestPaperJournalPJ30FaultPoisonAndWriteAll(t *testing.T) {
	for _, fault := range []string{"short", "zero", "write-error", "file-sync", "dir-sync", "parent-sync"} {
		t.Run(fault, func(t *testing.T) {
			j, e := New([]byte(literalInput), fixturePath(t))
			if e != nil {
				t.Fatal(e)
			}
			defer j.Close()
			before := bytes.Clone(j.bytes)
			realWrite := j.writeFn
			switch fault {
			case "short":
				j.writeFn = func(b []byte) (int, error) {
					if len(b) > 7 {
						b = b[:7]
					}
					return realWrite(b)
				}
			case "zero":
				j.writeFn = func([]byte) (int, error) { return 0, nil }
			case "write-error":
				j.writeFn = func(b []byte) (int, error) { n, _ := realWrite(b[:7]); return n, io.ErrClosedPipe }
			case "file-sync":
				j.syncFile = func() error { return syscall.EIO }
			case "dir-sync":
				j.syncDir = func() error { return syscall.EIO }
			case "parent-sync":
				j.syncParent = func() error { return syscall.EIO }
			}
			r, err := j.Complete()
			if fault == "short" {
				if err != nil || r["result"] != "PASS" {
					t.Fatal(r, err)
				}
				return
			}
			assertNoState(t, r, err, "DURABILITY_UNKNOWN")
			if !j.poison {
				t.Fatal("not poisoned")
			}
			physical, _ := os.ReadFile(j.file.Name())
			_ = physical
			snapshot, _ := j.file.Stat()
			j.syncFile = func() error { return nil }
			j.writeFn = realWrite
			_, err = j.Complete()
			if err == nil {
				t.Fatal("same process retry")
			}
			after, _ := j.file.Stat()
			if after.Size() != snapshot.Size() || !bytes.Equal(j.bytes, before) {
				t.Fatal("retry changed state/log")
			}
		})
	}
}
func TestPaperJournalPJ41RecoveryBarrierWithholdsNoopState(t *testing.T) {
	for _, fault := range []string{"file", "namespace", "parent"} {
		t.Run(fault, func(t *testing.T) {
			// Fixture models complete CLOSE bytes with the preceding writer's acknowledgement unknown.
			p := installJournal(t, []byte(literalJournal))
			j, e := Resume([]byte(literalInput), p)
			if e != nil {
				t.Fatal(e)
			}
			defer j.Close()
			var operations []string
			j.writeFn = func([]byte) (int, error) { t.Fatal("failed recovery appended"); return 0, io.ErrShortWrite }
			syncer := func(name string) func() error {
				return func() error {
					operations = append(operations, name)
					if name == fault {
						return syscall.EIO
					}
					return nil
				}
			}
			j.syncFile, j.syncDir, j.syncParent = syncer("file"), syncer("namespace"), syncer("parent")
			r, e := j.Complete()
			assertNoState(t, r, e, "DURABILITY_UNKNOWN")
			count := len(operations)
			j.syncFile, j.syncDir, j.syncParent = func() error { return nil }, func() error { return nil }, func() error { return nil }
			r, e = j.Complete()
			assertNoState(t, r, e, "DURABILITY_UNKNOWN")
			if len(operations) != count {
				t.Fatal("retried sync")
			}
			b, _ := os.ReadFile(filepath.Join(p, "journal.jsonl"))
			if string(b) != literalJournal {
				t.Fatal("changed bytes")
			}
		})
	}
}
func TestPaperJournalPJ36ResourceBounds(t *testing.T) {
	for name, b := range map[string][]byte{"input": append(bytes.Repeat([]byte{' '}, 1<<20), '\n'), "depth": []byte(strings.Repeat("[", 9) + strings.Repeat("]", 9) + "\n")} {
		t.Run(name, func(t *testing.T) {
			if _, e := ParseInput(b); e == nil {
				t.Fatal("unbounded")
			}
		})
	}
	raw := changed(t, func(a []any) {
		a[4] = append(a[4].([]any), a[4].([]any)...)
		for len(a[4].([]any)) <= 16 {
			a[4] = append(a[4].([]any), a[4].([]any)[0])
		}
	})
	if _, e := ParseInput(raw); e == nil {
		t.Fatal("observations")
	}
	for name, b := range map[string][]byte{"frame": append(bytes.Repeat([]byte{' '}, 65536), '\n'), "journal": append(bytes.Repeat([]byte{' '}, 4<<20), '\n'), "frame-count": bytes.Repeat([]byte("[]\n"), 65)} {
		t.Run(name, func(t *testing.T) {
			p := installJournal(t, b)
			if _, e := Resume([]byte(literalInput), p); e == nil {
				t.Fatal("unbounded log")
			}
		})
	}
}
func observationFixture(t *testing.T) ([]byte, Observation) {
	t.Helper()
	lines := strings.Split(literalObservationJournal, "\n")
	var frame []any
	json.Unmarshal([]byte(lines[1]), &frame)
	p := frame[7].([]any)
	reasons := []string{}
	for _, r := range p[2].([]any) {
		reasons = append(reasons, r.(string))
	}
	raw := append(canonical([]any{1, "OBSERVATION_ONLY", "paper-observation-fixture-001", ObservationProfileID, ObservationProfileDigest(), "CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3"}), '\n')
	return raw, Observation{p[0].(string), p[1].(string), reasons, p[3].([]any), p[4].([]any)}
}
func TestPaperJournalObservationLiteralAndRecovery(t *testing.T) {
	raw, o := observationFixture(t)
	p := filepath.Join(privateRoot(t), "paper-observation-fixture-001")
	j, e := legacyFixtureJournal(t, raw, p)
	if e != nil {
		t.Fatal(e)
	}
	if e = j.RecordObservation(o); e != nil {
		t.Fatal(e)
	}
	r, e := j.Complete()
	if e != nil || ExitCode(r, e) != 20 || r["cash_lamports"] != nil || r["durable_ack"] != true {
		t.Fatal(r, e)
	}
	if string(j.bytes) != literalObservationJournal {
		t.Fatalf("observation literal mismatch\n%s", j.bytes)
	}
	j.Close()
	r, e = Reconcile(raw, p)
	if e != nil || r["durable_ack"] != false || r["result"] != "HOLD" {
		t.Fatal(r, e)
	}
	j, e = Resume(raw, p)
	if e != nil {
		t.Fatal(e)
	}
	defer j.Close()
	before := bytes.Clone(j.bytes)
	r, e = j.Complete()
	if e != nil || r["durable_ack"] != true || !bytes.Equal(j.bytes, before) {
		t.Fatal(r, e)
	}
}
func TestPaperJournalObservationInterruptedAndMalformed(t *testing.T) {
	raw, o := observationFixture(t)
	p := filepath.Join(privateRoot(t), "paper-observation-fixture-001")
	j, e := legacyFixtureJournal(t, raw, p)
	if e != nil {
		t.Fatal(e)
	}
	j.Close()
	j, e = Resume(raw, p)
	if e != nil {
		t.Fatal(e)
	}
	r, e := j.Complete()
	if e != nil || r["observed_status"] != "UNKNOWN_HOLD" {
		t.Fatal(r, e)
	}
	if !bytes.Contains(j.bytes, []byte("UNKNOWN_AFTER_CRASH")) {
		t.Fatal("invented zero calls")
	}
	j.Close()
	for _, name := range []string{"mode", "facts", "slot", "hash"} {
		t.Run(name, func(t *testing.T) {
			raw, o = observationFixture(t)
			p := filepath.Join(privateRoot(t), "paper-observation-fixture-001")
			j, e := legacyFixtureJournal(t, raw, p)
			if e != nil {
				t.Fatal(e)
			}
			defer j.Close()
			before := bytes.Clone(j.bytes)
			switch name {
			case "mode":
				o.DataMode = "ACTUAL_PASSED"
			case "facts":
				o.NormalizedFacts[15] = true
			case "slot":
				o.RequestSlots[0].([]any)[3] = "https://evil.invalid"
			case "hash":
				o.RequestSlots[0].([]any)[12] = some(strings.Repeat("0", 64))
			}
			if e = j.RecordObservation(o); e == nil {
				t.Fatal("bad observation")
			}
			if !bytes.Equal(before, j.bytes) {
				t.Fatal("mutated after invalid observation")
			}
		})
	}
}
func TestPaperJournalSelfChild(t *testing.T) {
	if len(os.Args) < 5 || os.Args[len(os.Args)-4] != "--paper-self-child" {
		return
	}
	mode, path := os.Args[len(os.Args)-3], os.Args[len(os.Args)-2]
	ready := os.Args[len(os.Args)-1]
	raw := []byte(literalInput)
	if mode == "observation-open" {
		raw, _ = observationFixture(t)
	}
	if strings.HasPrefix(mode, "recover-") || mode == "emit-uncertain-close" {
		var j *Journal
		var e error
		if mode == "emit-uncertain-close" {
			j, e = legacyFixtureJournal(t, raw, path)
		} else {
			j, e = Resume(raw, path)
		}
		if e != nil {
			os.Exit(30)
		}
		if mode == "emit-uncertain-close" {
			count := 0
			realSync := j.syncFile
			j.syncFile = func() error {
				count++
				if count == 4 {
					return syscall.EIO
				}
				return realSync()
			}
		} else {
			switch mode {
			case "recover-fail-file":
				j.syncFile = func() error { return syscall.EIO }
			case "recover-fail-directory":
				j.syncDir = func() error { return syscall.EIO }
			case "recover-fail-parent":
				j.syncParent = func() error { return syscall.EIO }
			case "recover-success":
			default:
				os.Exit(30)
			}
			j.writeFn = func([]byte) (int, error) { os.Exit(30); return 0, syscall.EIO }
		}
		r, e := j.Complete()
		j.Close()
		json.NewEncoder(os.Stdout).Encode(r)
		os.Exit(ExitCode(r, e))
	}
	if mode == "busy" || mode == "busy-reconcile" {
		var e error
		if mode == "busy" {
			_, e = Resume(raw, path)
		} else {
			_, e = Reconcile(raw, path)
		}
		if e != nil && ErrorReport(e)["reason_codes"].([]string)[0] == "BUSY" {
			os.Exit(20)
		}
		os.Exit(30)
	}
	if mode == "empty" {
		os.Mkdir(path, 0700)
		os.WriteFile(filepath.Join(path, "journal.jsonl"), nil, 0600)
	} else {
		j, e := legacyFixtureJournal(t, raw, path)
		if e != nil {
			os.Exit(30)
		}
		n := map[string]int{"open": 1, "buy": 2, "sell": 3, "close": 4, "buy-before-sync": 2, "buy-torn": 2, "observation-open": 1}[mode]
		if mode == "buy-before-sync" {
			j.syncFile = func() error {
				os.WriteFile(ready, []byte("ready"), 0600)
				time.Sleep(10 * time.Second)
				os.Exit(30)
				return syscall.ETIMEDOUT
			}
		}
		if mode == "buy-torn" {
			j.writeFn = func(b []byte) (int, error) {
				j.file.Write(b[:7])
				os.WriteFile(ready, []byte("ready"), 0600)
				time.Sleep(10 * time.Second)
				os.Exit(30)
				return 0, syscall.ETIMEDOUT
			}
		}
		var plan []planned
		if j.in.Mode == "PAPER_ONLY" {
			plan = paperPlan(j.in)
		}
		for len(j.frames) < n {
			p := plan[len(j.frames)]
			if e = j.append(p.frame, p.state); e != nil {
				os.Exit(30)
			}
		}
		// Deliberately keep descriptors and the lock live until the parent kills this process.
		if e = os.WriteFile(ready, []byte("ready"), 0600); e != nil {
			os.Exit(30)
		}
		time.Sleep(10 * time.Second)
		os.Exit(30)
	}
	os.WriteFile(ready, []byte("ready"), 0600)
	time.Sleep(10 * time.Second)
	os.Exit(30)
}
func TestPaperJournalPJ28PJ31To35CrashAndLockProcesses(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, stage := range []string{"empty", "open", "buy", "sell", "close", "buy-before-sync", "buy-torn"} {
		t.Run(stage, func(t *testing.T) {
			root := privateRoot(t)
			p := filepath.Join(root, "paper-contract-001")
			ready := filepath.Join(root, "ready")
			c := exec.Command(exe, "-test.run=^TestPaperJournalSelfChild$", "--", "--paper-self-child", stage, p, ready)
			var output bytes.Buffer
			c.Stdout = &output
			c.Stderr = &output
			if e = c.Start(); e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() {
				if c.ProcessState == nil {
					c.Process.Kill()
					c.Wait()
				}
			})
			deadline := time.Now().Add(5 * time.Second)
			for {
				if _, e = os.Stat(ready); e == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("child not ready %s", output.String())
				}
				time.Sleep(time.Millisecond)
			}
			if stage != "empty" {
				for _, kind := range []string{"busy", "busy-reconcile"} {
					busy := exec.Command(exe, "-test.run=^TestPaperJournalSelfChild$", "--", "--paper-self-child", kind, p, ready)
					err := busy.Run()
					var exit *exec.ExitError
					if !errors.As(err, &exit) || exit.ExitCode() != 20 {
						t.Fatal("unlocked cross-process access", kind, err)
					}
				}
			}
			if e = c.Process.Kill(); e != nil {
				t.Fatal(e)
			}
			c.Wait()
			before, _ := os.ReadFile(filepath.Join(p, "journal.jsonl"))
			r, e := Reconcile([]byte(literalInput), p)
			if stage == "empty" || stage == "buy-torn" {
				reason := "INITIALIZATION_UNKNOWN"
				if stage == "buy-torn" {
					reason = "TORN_TAIL"
				}
				assertNoState(t, r, e, reason)
				_, e = Resume([]byte(literalInput), p)
				if e == nil {
					t.Fatal("adopted incomplete bytes")
				}
				after, _ := os.ReadFile(filepath.Join(p, "journal.jsonl"))
				if !bytes.Equal(before, after) {
					t.Fatal("rewrote incomplete bytes")
				}
				return
			}
			if e != nil || r["durable_ack"] != false {
				t.Fatal(r, e)
			}
			j, e := Resume([]byte(literalInput), p)
			if e != nil {
				t.Fatal(e)
			}
			defer j.Close()
			r, e = j.Complete()
			if e != nil || r["cash_lamports"] != "9400" || r["realized_paper_pnl_lamports"] != "-600" || string(j.bytes) != literalJournal {
				t.Fatal(r, e)
			}
			if stage == "close" && !bytes.Equal(before, j.bytes) {
				t.Fatal("closed recovery appended")
			}
		})
	}
}

func TestPaperJournalObservationClosedSchemaReviewRegressions(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Observation)
	}{
		{"request-boolean", func(o *Observation) { o.RequestSlots[0].([]any)[4] = false }},
		{"request-array", func(o *Observation) { o.RequestSlots[0].([]any)[4] = []any{false} }},
		{"request-invalid-base64", func(o *Observation) { o.RequestSlots[0].([]any)[4] = "%%%" }},
		{"wrong-method", func(o *Observation) {
			s := o.RequestSlots[0].([]any)
			s[4] = base64.StdEncoding.EncodeToString([]byte(`{"jsonrpc":"2.0","id":1,"method":"sendTransaction","params":[]}`))
		}},
		{"duplicate-method", func(o *Observation) {
			s := o.RequestSlots[0].([]any)
			s[4] = base64.StdEncoding.EncodeToString([]byte(`{"jsonrpc":"2.0","id":1,"method":"sendTransaction","method":"getGenesisHash","params":[]}`))
		}},
		{"wrong-target", func(o *Observation) {
			s := o.RequestSlots[1].([]any)
			b, _ := base64.StdEncoding.DecodeString(s[4].(string))
			s[4] = base64.StdEncoding.EncodeToString(bytes.ReplaceAll(b, []byte("CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3"), []byte("11111111111111111111111111111111")))
		}},
		{"count-type", func(o *Observation) { o.NormalizedFacts[10].([]any)[1].([]any)[4] = []any{true, false} }},
		{"count-overflow", func(o *Observation) { o.NormalizedFacts[10].([]any)[1].([]any)[5] = some("18446744073709551616") }},
		{"negative-price", func(o *Observation) { o.NormalizedFacts[10].([]any)[1].([]any)[1] = "-1" }},
		{"exponent-limit", func(o *Observation) { o.NormalizedFacts[10].([]any)[1].([]any)[2] = "1e256" }},
		{"marketcap-type", func(o *Observation) { o.NormalizedFacts[10].([]any)[1].([]any)[7] = []any{true, false} }},
		{"observed-missing-facts", func(o *Observation) { o.NormalizedFacts[6] = []any{false} }},
		{"observed-missing-reason", func(o *Observation) { o.ReasonCodes = []string{"COSTS_UNKNOWN"} }},
		{"observed-gap-conflict", func(o *Observation) { o.NormalizedFacts[3] = some("2") }},
		{"observed-http-error", func(o *Observation) { o.RequestSlots[3].([]any)[9] = some("429") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw, o := observationFixture(t)
			c.change(&o)
			p := filepath.Join(privateRoot(t), "paper-observation-fixture-001")
			j, e := legacyFixtureJournal(t, raw, p)
			if e != nil {
				t.Fatal(e)
			}
			defer j.Close()
			before := bytes.Clone(j.bytes)
			if e = j.RecordObservation(o); e == nil {
				t.Fatal("accepted malformed transcript")
			}
			if !bytes.Equal(before, j.bytes) {
				t.Fatal("invalid append changed bytes")
			}
		})
	}
}
func TestPaperJournalPJ41ActualCloseSyncFailureAndFreshControl(t *testing.T) {
	for _, fault := range []string{"file", "directory"} {
		t.Run(fault, func(t *testing.T) {
			p := fixturePath(t)
			j, e := New([]byte(literalInput), p)
			if e != nil {
				t.Fatal(e)
			}
			count := 0
			actual := j.syncFile
			if fault == "directory" {
				actual = j.syncDir
			}
			hook := func() error {
				count++
				if count == 4 {
					return syscall.EIO
				}
				return actual()
			}
			if fault == "file" {
				j.syncFile = hook
			} else {
				j.syncDir = hook
			}
			r, e := j.Complete()
			assertNoState(t, r, e, "DURABILITY_UNKNOWN")
			j.Close()
			physical, _ := os.ReadFile(filepath.Join(p, "journal.jsonl"))
			if string(physical) != literalJournal {
				t.Fatal("fault not after full CLOSE")
			}
			recovered, e := Resume([]byte(literalInput), p)
			if e != nil {
				t.Fatal(e)
			}
			recovered.syncFile = func() error { return syscall.EIO }
			r, e = recovered.Complete()
			assertNoState(t, r, e, "DURABILITY_UNKNOWN")
			recovered.Close()
			recovered, e = Resume([]byte(literalInput), p)
			if e != nil {
				t.Fatal(e)
			}
			defer recovered.Close()
			r, e = recovered.Complete()
			if e != nil || r["durable_ack"] != true || r["cash_lamports"] != "9400" || !bytes.Equal(physical, recovered.bytes) {
				t.Fatal(r, e)
			}
		})
	}
}
func TestPaperJournalObservationRecoveryBarrierBeforeDirectAppend(t *testing.T) {
	raw, o := observationFixture(t)
	p := filepath.Join(privateRoot(t), "paper-observation-fixture-001")
	j, e := legacyFixtureJournal(t, raw, p)
	if e != nil {
		t.Fatal(e)
	}
	j.Close()
	j, e = Resume(raw, p)
	if e != nil {
		t.Fatal(e)
	}
	defer j.Close()
	before := bytes.Clone(j.bytes)
	j.syncFile = func() error { return syscall.EIO }
	j.writeFn = func([]byte) (int, error) { t.Fatal("append before recovery barrier"); return 0, io.ErrShortWrite }
	e = j.RecordObservation(o)
	if e == nil || !j.poison || !bytes.Equal(before, j.bytes) {
		t.Fatal(e)
	}
}

func TestPaperJournalObservationDedupAndCallerIsolation(t *testing.T) {
	raw, o := observationFixture(t)
	p := filepath.Join(privateRoot(t), "paper-observation-fixture-001")
	j, e := legacyFixtureJournal(t, raw, p)
	if e != nil {
		t.Fatal(e)
	}
	defer j.Close()
	if e = j.RecordObservation(o); e != nil {
		t.Fatal(e)
	}
	before := bytes.Clone(j.bytes)
	if e = j.RecordObservation(o); e != nil || !bytes.Equal(before, j.bytes) {
		t.Fatal("dedup", e)
	}
	o.NormalizedFacts[6] = some("9999")
	if e = j.RecordObservation(o); e == nil {
		t.Fatal("changed request dedup")
	}
	r, e := j.Complete()
	if e != nil {
		t.Fatal(e)
	}
	complete := bytes.Clone(j.bytes)
	r["observations"].([]any)[0].([]any)[4].([]any)[6] = some("8888")
	if _, e = j.Complete(); e != nil || !bytes.Equal(complete, j.bytes) {
		t.Fatal("caller mutated stored state", e)
	}
	_, o = observationFixture(t)
	j.syncFile = func() error { return syscall.EIO }
	if e = j.RecordObservation(o); e == nil {
		t.Fatal("durable dedup bypassed barrier")
	}
}

func TestPaperJournalAllSixCostsExplicitAndTipAccounting(t *testing.T) {
	for step := 0; step < 2; step++ {
		for index := 1; index <= 6; index++ {
			t.Run(fmt.Sprintf("step%d-cost%d", step, index), func(t *testing.T) {
				raw := changed(t, func(a []any) { paperCost(a, step)[index] = []any{false} })
				r, _ := completeFixture(t, raw)
				reasons := r["reason_codes"].([]string)
				if len(reasons) == 0 || reasons[0] != "COST_UNKNOWN" {
					t.Fatal(r)
				}
				if step == 0 && r["cash_lamports"] != "10000" || step == 1 && r["cash_lamports"] != "8900" {
					t.Fatal("unknown cost changed cash", r)
				}
			})
		}
	}
	r, _ := completeFixture(t, changed(t, func(a []any) {
		a[3].([]any)[4] = "100"
		paperCost(a, 0)[3] = some("50")
		paperCost(a, 1)[3] = some("50")
	}))
	if r["cash_lamports"] != "9300" || r["network_fees_lamports"] != "200" || r["realized_paper_pnl_lamports"] != "-700" {
		t.Fatal(r)
	}
}

func TestPaperJournalPJ41PJ42IndependentRecoveryProcesses(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, fault := range []string{"file", "directory", "parent"} {
		t.Run(fault, func(t *testing.T) {
			p := fixturePath(t)
			child := func(mode string, want int) Report {
				t.Helper()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, exe, "-test.run=^TestPaperJournalSelfChild$", "--", "--paper-self-child", mode, p, "unused")
				output, err := command.CombinedOutput()
				got := 0
				if err != nil {
					var exit *exec.ExitError
					if !errors.As(err, &exit) {
						t.Fatal(err)
					}
					got = exit.ExitCode()
				}
				if got != want {
					t.Fatalf("%s exit%d != %d: %s", mode, got, want, output)
				}
				var r Report
				if err = json.Unmarshal(output, &r); err != nil {
					t.Fatal(err, string(output))
				}
				wire := r["reason_codes"].([]any)
				codes := []string{}
				for _, value := range wire {
					codes = append(codes, value.(string))
				}
				r["reason_codes"] = codes
				t.Logf("%s exit%d %s", mode, got, output)
				return r
			}
			original := child("emit-uncertain-close", 20)
			assertNoState(t, original, syscall.EIO, "DURABILITY_UNKNOWN")
			before, e := os.ReadFile(filepath.Join(p, "journal.jsonl"))
			if e != nil || string(before) != literalJournal {
				t.Fatal("not complete uncertain CLOSE", e)
			}
			failed := child("recover-fail-"+fault, 20)
			assertNoState(t, failed, syscall.EIO, "DURABILITY_UNKNOWN")
			after, e := os.ReadFile(filepath.Join(p, "journal.jsonl"))
			if e != nil || !bytes.Equal(before, after) {
				t.Fatal("failed recovery appended or changed bytes", e)
			}
			model, e := Reconcile([]byte(literalInput), p)
			if e != nil || model["durable_ack"] != false || model["receipt_scope"] != "MODEL_VALIDATION_ONLY" {
				t.Fatal(model, e)
			}
			success := child("recover-success", 0)
			if success["durable_ack"] != true || success["cash_lamports"] != "9400" || success["realized_paper_pnl_lamports"] != "-600" || success["journal_bytes_sha256"] != rawHash(before) {
				t.Fatal(success)
			}
			after, e = os.ReadFile(filepath.Join(p, "journal.jsonl"))
			if e != nil || !bytes.Equal(before, after) {
				t.Fatal("successful no-op recovery appended", e)
			}
		})
	}
}

func TestPaperJournalActualFailureReportNegativeControls(t *testing.T) {
	expected := hold("DURABILITY_UNKNOWN")
	safe := ErrorReport(expected)
	if !failureReportWithholds(safe, expected, "DURABILITY_UNKNOWN") {
		t.Fatal("positive withheld control rejected")
	}
	for _, c := range []struct {
		key   string
		value any
	}{
		{"result", "PASS"}, {"reason_codes", []string{"OTHER"}}, {"durable_ack", true}, {"state_available", true}, {"cash_lamports", "0"}, {"position", []any{false}}, {"network_fees_lamports", "0"}, {"realized_paper_pnl_lamports", "0"}, {"state_digest", strings.Repeat("0", 64)}, {"receipt_scope", "DURABLE_PAPER_RECEIPT"}, {"durability_status", "SYNC_CONFIRMED_CURRENT_PROCESS"},
	} {
		t.Run(c.key, func(t *testing.T) {
			unsafe := copyReport(safe)
			unsafe[c.key] = c.value
			if failureReportWithholds(unsafe, expected, "DURABILITY_UNKNOWN") {
				t.Fatal("correct error masked unsafe actual report", unsafe)
			}
		})
	}
	for _, key := range []string{"cash_lamports", "position", "network_fees_lamports", "realized_paper_pnl_lamports", "state_digest"} {
		t.Run("missing-"+key, func(t *testing.T) {
			unsafe := copyReport(safe)
			delete(unsafe, key)
			if failureReportWithholds(unsafe, expected, "DURABILITY_UNKNOWN") {
				t.Fatal("missing null field accepted", unsafe)
			}
		})
	}

}
func TestPaperJournalObservationCrashFreshRecovery(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	root := privateRoot(t)
	path := filepath.Join(root, "paper-observation-fixture-001")
	ready := filepath.Join(root, "ready")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, exe, "-test.run=^TestPaperJournalSelfChild$", "--", "--paper-self-child", "observation-open", path, ready)
	var output bytes.Buffer
	child.Stdout = &output
	child.Stderr = &output
	if e = child.Start(); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if child.ProcessState == nil {
			child.Process.Kill()
			child.Wait()
		}
	})
	for {
		if _, e = os.Stat(ready); e == nil {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("observation child not ready", output.String())
		}
		time.Sleep(time.Millisecond)
	}
	if e = child.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	child.Wait()
	raw, _ := observationFixture(t)
	j, e := Resume(raw, path)
	if e != nil {
		t.Fatal(e)
	}
	defer j.Close()
	r, e := j.Complete()
	if e != nil || ExitCode(r, nil) != 20 || r["observed_status"] != "UNKNOWN_HOLD" || r["cash_lamports"] != nil || r["durable_ack"] != true {
		t.Fatal(r, e)
	}
	payload := r["observations"].([]any)[0].([]any)
	if payload[1] != "UNKNOWN_HOLD" || !bytes.Contains(canonical(payload[2]), []byte("CAPTURE_INTERRUPTED")) {
		t.Fatal(payload)
	}
	for _, slot := range payload[3].([]any) {
		s := slot.([]any)
		if s[5] != "UNKNOWN_AFTER_CRASH" || !bytes.Equal(canonical(s[6]), []byte(`[false]`)) {
			t.Fatal("invented acquisition evidence", s)
		}
	}
}

var v2JournalCases = []struct{ name, input, record, journal, open, head, state string }{
	{"valid", "[1,\"OBSERVATION_ONLY\",\"paper-v2-valid-001\",\"solana-helius-mint-observation-v2\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"So11111111111111111111111111111111111111112\"]\n", "[\"SYNTHETIC_CAPTURE_FIXTURE\",\"OBSERVED_HOLD\",[\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000500000\"],[true,\"1795824000500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824001000000\"],[true,\"1795824001000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"COMPLETED\",[true,\"1795824001500000\"],[true,\"1795824001500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]]],[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\"],[\"PRESENT\"],[true,[\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"d9efcca9f239daa97340013a5dd916d48694d3c21c8d4440e10d2e1e1c003d0d\"]", "[1,\"OBSERVATION_ONLY\",\"paper-v2-valid-001\",\"0\",\"open\",[false],\"OBSERVATION_OPEN\",[\"46f3671279a2a6aa1bad298e692a23ea6ebd1f71f3acbd323ce3d264c3a91c20\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"NO_PAPER_INVENTORY\"],\"aefc2ba68855ccdd31886e75aa63d2e1d33b97f853cca4765fc4e08f7de80368\",\"6cd0981c79b4b82618dad18cc63bf404bed922d13dcc4910c116a748668b1f9b\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-valid-001\",\"1\",\"observe\",[true,\"6cd0981c79b4b82618dad18cc63bf404bed922d13dcc4910c116a748668b1f9b\"],\"OBSERVATION_HOLD\",[\"SYNTHETIC_CAPTURE_FIXTURE\",\"OBSERVED_HOLD\",[\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000500000\"],[true,\"1795824000500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824001000000\"],[true,\"1795824001000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"COMPLETED\",[true,\"1795824001500000\"],[true,\"1795824001500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]]],[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\"],[\"PRESENT\"],[true,[\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"d9efcca9f239daa97340013a5dd916d48694d3c21c8d4440e10d2e1e1c003d0d\"],\"234ec9b553b400a6cbd7b827bcc99c9c0212436d1be19444ff38d635945354f5\",\"e1b8c83c2d5f78a471e03f0130a955c80ec2588fa2b8e975d56454228a38526a\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-valid-001\",\"2\",\"close\",[true,\"e1b8c83c2d5f78a471e03f0130a955c80ec2588fa2b8e975d56454228a38526a\"],\"OBSERVATION_CLOSE\",[\"OBSERVED_HOLD\",\"712f6b43a5d4bc4c7862b8319307cb0a779d0aaa7b8aa8a25c21fbebb90b03bf\",\"NO_PAPER_FILL\"],\"646b93800e8f1b35d1602b3291be6da7cc34b10ded95f2d2c0c03b4183a716e4\",\"fdbe5ee2e5d513125c8588ec090cf64345d21882b88ea003aa7cbd5626ef10f3\"]\n", "[1,\"OBSERVATION_ONLY\",\"paper-v2-valid-001\",\"0\",\"open\",[false],\"OBSERVATION_OPEN\",[\"46f3671279a2a6aa1bad298e692a23ea6ebd1f71f3acbd323ce3d264c3a91c20\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"NO_PAPER_INVENTORY\"],\"aefc2ba68855ccdd31886e75aa63d2e1d33b97f853cca4765fc4e08f7de80368\",\"6cd0981c79b4b82618dad18cc63bf404bed922d13dcc4910c116a748668b1f9b\"]\n", "fdbe5ee2e5d513125c8588ec090cf64345d21882b88ea003aa7cbd5626ef10f3", "646b93800e8f1b35d1602b3291be6da7cc34b10ded95f2d2c0c03b4183a716e4"},
	{"refusal", "[1,\"OBSERVATION_ONLY\",\"paper-v2-refusal-001\",\"solana-helius-mint-observation-v2\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"So11111111111111111111111111111111111111112\"]\n", "[\"SYNTHETIC_CAPTURE_FIXTURE\",\"UNKNOWN_HOLD\",[\"HTTP_ERROR\",\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"HTTP_ERROR\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"403\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[true,\"HTTP_ERROR\"]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]]],[[false],[false],[false],[false],[false],[false],[false],[false],[\"UNKNOWN\"],[\"UNKNOWN\"],[false],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"9ac800c847bc850c4be6465e7b5e2fff904926248f72bf55207011eb58d63a96\"]", "[1,\"OBSERVATION_ONLY\",\"paper-v2-refusal-001\",\"0\",\"open\",[false],\"OBSERVATION_OPEN\",[\"2f454b0685212894a8625b7900b2dac49560d048873af25606c5f5876225eef7\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"NO_PAPER_INVENTORY\"],\"c63ad2e154395ff27d495396306cd43ca36397ec1e16c51822e7ef43a873d9ce\",\"c312817285ea083af7b62a3f9d2804f39d5af8fc8a4709a2afd5da40d4f48d0e\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-refusal-001\",\"1\",\"observe\",[true,\"c312817285ea083af7b62a3f9d2804f39d5af8fc8a4709a2afd5da40d4f48d0e\"],\"OBSERVATION_HOLD\",[\"SYNTHETIC_CAPTURE_FIXTURE\",\"UNKNOWN_HOLD\",[\"HTTP_ERROR\",\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"HTTP_ERROR\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"403\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[true,\"HTTP_ERROR\"]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]]],[[false],[false],[false],[false],[false],[false],[false],[false],[\"UNKNOWN\"],[\"UNKNOWN\"],[false],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"9ac800c847bc850c4be6465e7b5e2fff904926248f72bf55207011eb58d63a96\"],\"41bf50d21f6c5dfc73b95e668ac9e8a4227694d18a5eb0f068046b86988c6f4a\",\"256d6c0a475248476ff4fbb5ffb876f541ec7df798cac6cc7acdb92fc651bb7b\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-refusal-001\",\"2\",\"close\",[true,\"256d6c0a475248476ff4fbb5ffb876f541ec7df798cac6cc7acdb92fc651bb7b\"],\"OBSERVATION_CLOSE\",[\"UNKNOWN_HOLD\",\"dca93ef29e28c303f86c69853923f4f484046c0d7200251fbd9ff68b5df6c71a\",\"NO_PAPER_FILL\"],\"2258af1ca32a85c34905f338dba301c9ae350aebdae19c2ad6c7b34658087987\",\"41a44f3e18812adce3a50f5919295f33dae4fcce7245b7ad285558a29e1a06a2\"]\n", "[1,\"OBSERVATION_ONLY\",\"paper-v2-refusal-001\",\"0\",\"open\",[false],\"OBSERVATION_OPEN\",[\"2f454b0685212894a8625b7900b2dac49560d048873af25606c5f5876225eef7\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"NO_PAPER_INVENTORY\"],\"c63ad2e154395ff27d495396306cd43ca36397ec1e16c51822e7ef43a873d9ce\",\"c312817285ea083af7b62a3f9d2804f39d5af8fc8a4709a2afd5da40d4f48d0e\"]\n", "41a44f3e18812adce3a50f5919295f33dae4fcce7245b7ad285558a29e1a06a2", "2258af1ca32a85c34905f338dba301c9ae350aebdae19c2ad6c7b34658087987"},
	{"interrupted", "[1,\"OBSERVATION_ONLY\",\"paper-v2-interrupted-001\",\"solana-helius-mint-observation-v2\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"So11111111111111111111111111111111111111112\"]\n", "[\"RECORDED_CAPTURE\",\"UNKNOWN_HOLD\",[\"CAPTURE_INTERRUPTED\",\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]]],[[false],[false],[false],[false],[false],[false],[false],[false],[\"UNKNOWN\"],[\"UNKNOWN\"],[false],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"9ac800c847bc850c4be6465e7b5e2fff904926248f72bf55207011eb58d63a96\"]", "[1,\"OBSERVATION_ONLY\",\"paper-v2-interrupted-001\",\"0\",\"open\",[false],\"OBSERVATION_OPEN\",[\"69a8243bce444ce2a8ad7f1e7b7aa078c69786718bce782bbd92b582df19f8f3\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"NO_PAPER_INVENTORY\"],\"2e60310264f64941db17564caf9b146c99f8537b3ea45cd6bf9401a0c3a95839\",\"177324436f6623e2ecb5a052af7e6ac17916067cfa223dfa686d7f23aa615202\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-interrupted-001\",\"1\",\"observe\",[true,\"177324436f6623e2ecb5a052af7e6ac17916067cfa223dfa686d7f23aa615202\"],\"OBSERVATION_HOLD\",[\"RECORDED_CAPTURE\",\"UNKNOWN_HOLD\",[\"CAPTURE_INTERRUPTED\",\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]]],[[false],[false],[false],[false],[false],[false],[false],[false],[\"UNKNOWN\"],[\"UNKNOWN\"],[false],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"9ac800c847bc850c4be6465e7b5e2fff904926248f72bf55207011eb58d63a96\"],\"cd5e5d225732ab7e426f106b99a26b3463d0aa792f4fc6251482e876d66f11fd\",\"6d16b95ff83d012a391d55235903ad900653cba7e5a2a940f9f1d54dabba5f65\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-interrupted-001\",\"2\",\"close\",[true,\"6d16b95ff83d012a391d55235903ad900653cba7e5a2a940f9f1d54dabba5f65\"],\"OBSERVATION_CLOSE\",[\"UNKNOWN_HOLD\",\"4b9123cb70a4ccde0a1454cfa192fceeedb281f890340d99de1fe808e3072372\",\"NO_PAPER_FILL\"],\"1095c535c4f8904bc4c4444d79801b23c03c3796e7d8f4fc33bb17164e2270c0\",\"f317a1f6add11bb9d228e91363c5ccab4a989ad0fc57bb6fbc1c2219b9e78117\"]\n", "[1,\"OBSERVATION_ONLY\",\"paper-v2-interrupted-001\",\"0\",\"open\",[false],\"OBSERVATION_OPEN\",[\"69a8243bce444ce2a8ad7f1e7b7aa078c69786718bce782bbd92b582df19f8f3\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"NO_PAPER_INVENTORY\"],\"2e60310264f64941db17564caf9b146c99f8537b3ea45cd6bf9401a0c3a95839\",\"177324436f6623e2ecb5a052af7e6ac17916067cfa223dfa686d7f23aa615202\"]\n", "f317a1f6add11bb9d228e91363c5ccab4a989ad0fc57bb6fbc1c2219b9e78117", "1095c535c4f8904bc4c4444d79801b23c03c3796e7d8f4fc33bb17164e2270c0"},
}
var v2ReplayCases = []struct{ name, record, reason string }{
	{"extra-slot-body", "[\"SYNTHETIC_CAPTURE_FIXTURE\",\"OBSERVED_HOLD\",[\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false],{\"body\":\"FAKE_V2_TEST_ONLY_SENTINEL_A\"}],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000500000\"],[true,\"1795824000500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824001000000\"],[true,\"1795824001000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"COMPLETED\",[true,\"1795824001500000\"],[true,\"1795824001500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]]],[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\"],[\"PRESENT\"],[true,[\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"d9efcca9f239daa97340013a5dd916d48694d3c21c8d4440e10d2e1e1c003d0d\"]", "SCHEMA_INVALID"},
	{"extra-facts-field", "[\"SYNTHETIC_CAPTURE_FIXTURE\",\"OBSERVED_HOLD\",[\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000500000\"],[true,\"1795824000500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824001000000\"],[true,\"1795824001000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"COMPLETED\",[true,\"1795824001500000\"],[true,\"1795824001500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]]],[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\"],[\"PRESENT\"],[true,[\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false,{\"response_full_digest\":\"0000000000000000000000000000000000000000000000000000000000000000\"}],\"d9efcca9f239daa97340013a5dd916d48694d3c21c8d4440e10d2e1e1c003d0d\"]", "SCHEMA_INVALID"},
	{"extra-market-pair", "[\"SYNTHETIC_CAPTURE_FIXTURE\",\"OBSERVED_HOLD\",[\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000500000\"],[true,\"1795824000500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824001000000\"],[true,\"1795824001000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"COMPLETED\",[true,\"1795824001500000\"],[true,\"1795824001500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]]],[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\"],[\"PRESENT\"],[true,[\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"d9efcca9f239daa97340013a5dd916d48694d3c21c8d4440e10d2e1e1c003d0d\"]", "OBSERVATION_INVALID"},
	{"authority-address", "[\"SYNTHETIC_CAPTURE_FIXTURE\",\"OBSERVED_HOLD\",[\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000500000\"],[true,\"1795824000500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824001000000\"],[true,\"1795824001000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"COMPLETED\",[true,\"1795824001500000\"],[true,\"1795824001500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]]],[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\",\"So11111111111111111111111111111111111111112\"],[\"PRESENT\"],[true,[\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"d9efcca9f239daa97340013a5dd916d48694d3c21c8d4440e10d2e1e1c003d0d\"]", "OBSERVATION_INVALID"},
	{"status-pass", "[\"SYNTHETIC_CAPTURE_FIXTURE\",\"PASS\",[\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000500000\"],[true,\"1795824000500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824001000000\"],[true,\"1795824001000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"COMPLETED\",[true,\"1795824001500000\"],[true,\"1795824001500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]]],[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\"],[\"PRESENT\"],[true,[\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"d9efcca9f239daa97340013a5dd916d48694d3c21c8d4440e10d2e1e1c003d0d\"]", "OBSERVATION_INVALID"},
	{"unknown-reason", "[\"SYNTHETIC_CAPTURE_FIXTURE\",\"OBSERVED_HOLD\",[\"FAKE_V2_TEST_ONLY_SENTINEL_A\",\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000500000\"],[true,\"1795824000500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824001000000\"],[true,\"1795824001000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"COMPLETED\",[true,\"1795824001500000\"],[true,\"1795824001500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]]],[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\"],[\"PRESENT\"],[true,[\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"d9efcca9f239daa97340013a5dd916d48694d3c21c8d4440e10d2e1e1c003d0d\"]", "OBSERVATION_INVALID"},
}

// Legacy tests begin with frozen offline bytes; production New must not create a v1 capture.
func legacyFixtureJournal(t *testing.T, raw []byte, path string) (*Journal, error) {
	t.Helper()
	in, err := ParseInput(raw)
	if err != nil || in.Mode != "OBSERVATION_ONLY" || in.ObservationV2() {
		return New(raw, path)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		return nil, err
	}
	open := strings.SplitN(literalObservationJournal, "\n", 2)[0] + "\n"
	if err := os.WriteFile(filepath.Join(path, "journal.jsonl"), []byte(open), 0600); err != nil {
		return nil, err
	}
	return Resume(raw, path)
}
func v2Observation(t *testing.T, record string) Observation {
	t.Helper()
	var value []any
	if err := json.Unmarshal([]byte(record), &value); err != nil {
		t.Fatal(err)
	}
	var reasons []string
	for _, reason := range value[2].([]any) {
		reasons = append(reasons, reason.(string))
	}
	return Observation{value[0].(string), value[1].(string), reasons, value[3].([]any), value[4].([]any)}
}
func TestPaperJournalV2LiteralGoldens(t *testing.T) {
	if ObservationProfileV2Digest() != "1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462" {
		t.Fatal("profile digest")
	}
	for _, fixture := range v2JournalCases {
		t.Run(fixture.name, func(t *testing.T) {
			in, err := ParseInput([]byte(fixture.input))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(privateRoot(t), in.RunID)
			j, err := New([]byte(fixture.input), path)
			if err != nil {
				t.Fatal(err)
			}
			if fixture.name == "interrupted" {
				if err = j.Close(); err != nil {
					t.Fatal(err)
				}
				j, err = Resume([]byte(fixture.input), path)
				if err != nil {
					t.Fatal(err)
				}
			} else if err = j.RecordObservation(v2Observation(t, fixture.record)); err != nil {
				t.Fatal(err)
			}
			if fixture.name != "interrupted" {
				before := bytes.Clone(j.bytes)
				if err = j.RecordObservation(v2Observation(t, fixture.record)); err != nil || !bytes.Equal(before, j.bytes) {
					t.Fatal("duplicate observation changed bytes or effect", err)
				}
				conflict := v2Observation(t, fixture.record)
				conflict.DataMode = "LIVE_CAPTURE"
				if err = j.RecordObservation(conflict); err == nil || !bytes.Equal(before, j.bytes) {
					t.Fatal("conflicting duplicate adopted or mutated bytes", err)
				}
			}
			report, err := j.Complete()
			if err != nil || ExitCode(report, nil) != 20 || report["contract_version"] != 2 || report["journal_head_digest"] != fixture.head || report["state_digest"] != fixture.state || string(j.bytes) != fixture.journal || report["durable_ack"] != true || report["cash_lamports"] != nil || report["source_bytes_verified"] != false {
				t.Fatalf("golden mismatch %v %v\n%s", report, err, j.bytes)
			}
			if err = j.Close(); err != nil {
				t.Fatal(err)
			}
			report, err = Reconcile([]byte(fixture.input), path)
			if err != nil || report["durable_ack"] != false || report["receipt_scope"] != "MODEL_VALIDATION_ONLY" || report["state_digest"] != fixture.state {
				t.Fatal("readonly semantics", report, err)
			}
		})
	}
}
func TestPaperJournalV2FreshRecoveryBarrier(t *testing.T) {
	fixture := v2JournalCases[1]
	t.Run("torn-tail-refuses-extension", func(t *testing.T) {
		in, err := ParseInput([]byte(fixture.input))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(privateRoot(t), in.RunID)
		if err = os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		before := []byte(strings.TrimSuffix(fixture.journal, "\n"))
		file := filepath.Join(path, "journal.jsonl")
		if err = os.WriteFile(file, before, 0600); err != nil {
			t.Fatal(err)
		}
		report, err := Reconcile([]byte(fixture.input), path)
		assertNoState(t, report, err, "TORN_TAIL")
		if _, err = Resume([]byte(fixture.input), path); err == nil || ExitCode(in.ErrorReport(err), nil) != 20 {
			t.Fatal("torn log resumed", err)
		}
		after, err := os.ReadFile(file)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("torn log was repaired or extended", err)
		}
	})
	for _, fault := range []string{"file", "directory", "parent", "control"} {
		t.Run(fault, func(t *testing.T) {
			in, err := ParseInput([]byte(fixture.input))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(privateRoot(t), in.RunID)
			if err = os.Mkdir(path, 0700); err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(path, "journal.jsonl"), []byte(fixture.journal), 0600); err != nil {
				t.Fatal(err)
			}
			j, err := Resume([]byte(fixture.input), path)
			if err != nil {
				t.Fatal(err)
			}
			switch fault {
			case "file":
				j.syncFile = func() error { return syscall.EIO }
			case "directory":
				j.syncDir = func() error { return syscall.EIO }
			case "parent":
				j.syncParent = func() error { return syscall.EIO }
			}
			report, err := j.Complete()
			if fault != "control" {
				assertNoState(t, report, err, "DURABILITY_UNKNOWN")
				if report["contract_version"] != 2 || report["source_bytes_verified"] != false {
					t.Fatal("v2 error schema")
				}
			} else if err != nil || report["durable_ack"] != true || report["state_digest"] != fixture.state {
				t.Fatal(report, err)
			}
			if err = j.Close(); err != nil && fault == "control" {
				t.Fatal(err)
			}
			actual, err := os.ReadFile(filepath.Join(path, "journal.jsonl"))
			if err != nil || string(actual) != fixture.journal {
				t.Fatal("no-op extension or mutation", err)
			}
		})
	}
}
func TestPaperJournalV2ClosedSchema(t *testing.T) {
	fixture := v2JournalCases[0]
	t.Run("unknown-after-four-completed-slots", func(t *testing.T) {
		in, err := ParseInput([]byte(fixture.input))
		if err != nil {
			t.Fatal(err)
		}
		j, err := New([]byte(fixture.input), filepath.Join(privateRoot(t), in.RunID))
		if err != nil {
			t.Fatal(err)
		}
		observation := v2Observation(t, fixture.record)
		observation.Status = "UNKNOWN_HOLD"
		observation.ReasonCodes = append([]string{"REQUEST_INVALID"}, observation.ReasonCodes...)
		observation.NormalizedFacts = observationV2UnknownFacts()
		if err = j.RecordObservation(observation); err == nil {
			t.Fatal("pre-request refusal accepted after all requests completed")
		}
		if err = j.Close(); err != nil {
			t.Fatal(err)
		}
	})
	for _, challenge := range v2ReplayCases {
		t.Run(challenge.name, func(t *testing.T) {
			in, err := ParseInput([]byte(fixture.input))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(privateRoot(t), in.RunID)
			j, err := New([]byte(fixture.input), path)
			if err != nil {
				t.Fatal(err)
			}
			before := bytes.Clone(j.bytes)
			err = j.RecordObservation(v2Observation(t, challenge.record))
			if err == nil || in.ErrorReport(err)["reason_codes"].([]string)[0] != challenge.reason || !bytes.Equal(j.bytes, before) {
				t.Fatal("bad record accepted or wrong refusal", err)
			}
			if err = j.Close(); err != nil {
				t.Fatal(err)
			}
			var record []any
			if err = json.Unmarshal([]byte(challenge.record), &record); err != nil {
				t.Fatal(err)
			}
			record[5] = in.observationDigest("facts", record[4])
			open, err := boundedJSON([]byte(strings.TrimSuffix(fixture.open, "\n")), 6<<20, true)
			if err != nil {
				t.Fatal(err)
			}
			first := open.([]any)
			recordHash := in.observationDigest("record", record)
			state1 := []any{1, "OBSERVATION_ONLY", in.RunID, in.profile, in.Mint, "OPEN", record[1], []any{true, recordHash}}
			frame1 := []any{1, "OBSERVATION_ONLY", in.RunID, "1", "observe", []any{true, first[9]}, "OBSERVATION_HOLD", record, in.observationDigest("state", state1)}
			frame1 = append(frame1, in.observationDigest("journal-frame", frame1))
			bad := append(bytes.Clone(before), append(canonical(frame1), '\n')...)
			if err = os.WriteFile(filepath.Join(path, "journal.jsonl"), bad, 0600); err != nil {
				t.Fatal(err)
			}
			report, err := Reconcile([]byte(fixture.input), path)
			if err == nil || report["reason_codes"].([]string)[0] != challenge.reason || report["state_available"] != false || report["durable_ack"] != false || ExitCode(report, nil) != 30 {
				t.Fatal("redigested invalid replay admitted", report, err)
			}
		})
	}
	for _, readState := range []string{"NO_RESPONSE", "COMPLETE_DISCARDED", "INCOMPLETE_DISCARDED", "READ_FAILED_DISCARDED", "UNSUPPORTED_ENCODING_DISCARDED"} {
		t.Run("invalid-clock-"+readState, func(t *testing.T) {
			fixture := v2JournalCases[1]
			in, err := ParseInput([]byte(fixture.input))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(privateRoot(t), in.RunID)
			j, err := New([]byte(fixture.input), path)
			if err != nil {
				t.Fatal(err)
			}
			observation := v2Observation(t, fixture.record)
			observation.ReasonCodes[0] = "LOCAL_CLOCK_UNKNOWN"
			slot := observation.RequestSlots[0].([]any)
			slot[4], slot[5], slot[6], slot[7], slot[9], slot[11] = "REJECTED_BODY", []any{false}, []any{false}, []any{false}, readState, []any{true, "LOCAL_CLOCK_UNKNOWN"}
			if readState == "NO_RESPONSE" {
				slot[8] = []any{false}
			}
			if err = j.RecordObservation(observation); err != nil {
				t.Fatal("clock refusal lost truthful body-read classification", err)
			}
			report, err := j.Complete()
			if err != nil || report["result"] != "HOLD" || report["cash_lamports"] != nil || report["observed_status"] != "UNKNOWN_HOLD" {
				t.Fatal(report, err)
			}
			if err = j.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestPaperJournalV2LegacyOfflineOnly(t *testing.T) {
	raw, _ := observationFixture(t)
	path := filepath.Join(privateRoot(t), "paper-observation-fixture-001")
	if _, err := New(raw, path); err == nil || ErrorReport(err)["reason_codes"].([]string)[0] != "LEGACY_CAPTURE_DISABLED" {
		t.Fatal("legacy creation admitted", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("legacy created namespace")
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "journal.jsonl"), []byte(literalObservationJournal), 0600); err != nil {
		t.Fatal(err)
	}
	report, err := Reconcile(raw, path)
	if err != nil || report["contract_version"] != 1 || report["journal_bytes_sha256"] != "953ba94810ae4ba47bd95cff6fa99926f04a73e862cba77cb18a089116db8900" {
		t.Fatal("legacy bytes reinterpreted", report, err)
	}
	j, err := Resume(raw, path)
	if err != nil {
		t.Fatal(err)
	}
	report, err = j.Complete()
	if err != nil || string(j.bytes) != literalObservationJournal || report["durable_ack"] != true {
		t.Fatal("legacy no-op changed bytes", report, err)
	}
	if err = j.Close(); err != nil {
		t.Fatal(err)
	}
}
