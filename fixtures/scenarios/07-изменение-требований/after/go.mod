module demo.test/app

go 1.22

require (
  corp.test/auth v1.0.0
  corp.test/crypto v1.0.0
  corp.test/log v1.0.0
)

replace corp.test/auth => ./vendor_auth
replace corp.test/crypto => ../../../modules/crypto-v1
replace corp.test/log => ../../../modules/log
