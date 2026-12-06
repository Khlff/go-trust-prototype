module demo.test/app

go 1.22

require (
    corp.test/auth v1.1.0
)

replace corp.test/auth => ../../../modules/auth-v2bad
replace corp.test/crypto => ../../../modules/crypto-v1
replace evil.test/collector => ../../../modules/evil
