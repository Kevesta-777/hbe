package crypt

import (
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type CryptAction struct {
	Context *rrcontext.Context
}

func NewCryptAction(context *rrcontext.Context) *CryptAction {

	return &CryptAction{
		Context: context,
	}
}

func (m *CryptAction) EncryptCreditCardInfo(creditCardInfoOriginal *models.CreditCardInfo) (*models.CreditCardInfo, error) {

	var creditCardInfo *models.CreditCardInfo

	utils.Clone(creditCardInfoOriginal, &creditCardInfo)

	publicKey, err := utils.PreparePublicKey(m.Context.Profile.GetVariableValueOrEmpty(repository.RsaDataPublicKeyEnum))

	creditCardInfo.CardType, err = utils.RSAEncrypt(creditCardInfo.CardType, "", publicKey)
	creditCardInfo.Cvc, err = utils.RSAEncrypt(creditCardInfo.Cvc, "", publicKey)
	creditCardInfo.ExpiryDate, err = utils.RSAEncrypt(creditCardInfo.ExpiryDate, "", publicKey)
	creditCardInfo.HolderName, err = utils.RSAEncrypt(creditCardInfo.HolderName, "", publicKey)
	creditCardInfo.CountryOfIssue, err = utils.RSAEncrypt(creditCardInfo.CountryOfIssue, "", publicKey)
	creditCardInfo.Last4 = creditCardInfo.Number[len(creditCardInfo.Number)-4:]
	creditCardInfo.Number, err = utils.RSAEncrypt(creditCardInfo.Number, "", publicKey)
	creditCardInfo.IssuingBank, err = utils.RSAEncrypt(creditCardInfo.IssuingBank, "", publicKey)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError, "EncryptCreditCardInfo -> RSAEncrypt", err.Error())
	}

	return creditCardInfo, err
}

func (m *CryptAction) DecryptCreditCardInfo(creditCardInfoOriginal *models.CreditCardInfo) (*models.CreditCardInfo, error) {

	var creditCardInfo *models.CreditCardInfo

	utils.Clone(creditCardInfoOriginal, &creditCardInfo)

	privateKey, err := utils.PreparePrivateKey(m.Context.Profile.GetVariableValueOrEmpty(repository.RsaDataPrivateKeyEnum))

	creditCardInfo.CardType, err = utils.RSADecrypt(creditCardInfo.CardType, "", privateKey)
	creditCardInfo.Cvc, err = utils.RSADecrypt(creditCardInfo.Cvc, "", privateKey)
	creditCardInfo.ExpiryDate, err = utils.RSADecrypt(creditCardInfo.ExpiryDate, "", privateKey)
	creditCardInfo.HolderName, err = utils.RSADecrypt(creditCardInfo.HolderName, "", privateKey)
	creditCardInfo.CountryOfIssue, err = utils.RSADecrypt(creditCardInfo.CountryOfIssue, "", privateKey)
	creditCardInfo.Number, err = utils.RSADecrypt(creditCardInfo.Number, "", privateKey)
	creditCardInfo.IssuingBank, err = utils.RSADecrypt(creditCardInfo.IssuingBank, "", privateKey)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError, "DecryptCreditCardInfo -> RSADecrypt", err.Error())
	}

	return creditCardInfo, err
}
