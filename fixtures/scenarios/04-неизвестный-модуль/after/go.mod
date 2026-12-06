module demo.test/app

go 1.22

require (
    corp.test/auth v1.1.0
)

replace corp.test/auth => ../../../modules/auth-v2partner
replace corp.test/crypto => ../../../modules/crypto-v1
replace partner.test/telemetry => ../../../modules/telemetry
