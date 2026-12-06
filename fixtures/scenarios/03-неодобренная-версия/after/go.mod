module demo.test/app

go 1.22

require (
    corp.test/crypto v1.1.0
)

replace corp.test/crypto => ../../../modules/crypto-v2
