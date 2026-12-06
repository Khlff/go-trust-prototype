module demo.test/app

go 1.22

require (
    corp.test/auth v1.0.0
)

replace corp.test/auth => ../../../modules/auth-v1
replace corp.test/crypto => ../../../modules/crypto-v1
