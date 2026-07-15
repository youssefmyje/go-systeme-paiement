package main

import (
	"errors"
	"fmt"
	"math"
)

// Payeur représente tout moyen de paiement capable de payer un montant.
type Payeur interface {
	Payer(montant float64) (string, error)
}

// CarteCredit représente un paiement par carte bancaire.
type CarteCredit struct {
	Numero    string
	Titulaire string
	Solde     float64
}

// Payer effectue un paiement par carte bancaire.
func (cc *CarteCredit) Payer(montant float64) (string, error) {
	if montant <= 0 {
		return "", errors.New("le montant doit être supérieur à zéro")
	}

	if cc.Solde < montant {
		return "", fmt.Errorf(
			"solde insuffisant sur la carte de %s : solde %.2f€, montant demandé %.2f€",
			cc.Titulaire,
			cc.Solde,
			montant,
		)
	}

	cc.Solde -= montant

	// Affichage des quatre derniers chiffres de la carte.
	derniersChiffres := cc.Numero

	if len(cc.Numero) >= 4 {
		derniersChiffres = cc.Numero[len(cc.Numero)-4:]
	}

	message := fmt.Sprintf(
		"Transaction CB #%s confirmée",
		derniersChiffres,
	)

	return message, nil
}

// PayPal représente un compte PayPal.
type PayPal struct {
	Email string
	Solde float64
}

// Payer effectue un paiement avec PayPal.
func (p *PayPal) Payer(montant float64) (string, error) {
	if montant <= 0 {
		return "", errors.New("le montant doit être supérieur à zéro")
	}

	if p.Solde < montant {
		return "", fmt.Errorf(
			"solde PayPal insuffisant : solde %.2f€, montant demandé %.2f€",
			p.Solde,
			montant,
		)
	}

	p.Solde -= montant

	message := fmt.Sprintf(
		"Paiement PayPal de %.2f€ vers %s",
		montant,
		p.Email,
	)

	return message, nil
}

// Crypto représente un portefeuille de cryptomonnaie.
// Le solde est exprimé dans la monnaie indiquée, par exemple en BTC.
type Crypto struct {
	Adresse string
	Solde   float64
	Monnaie string
}

// Payer effectue un paiement en cryptomonnaie.
// Dans cet exercice, 1 BTC vaut 50 000 euros.
func (c *Crypto) Payer(montant float64) (string, error) {
	if montant <= 0 {
		return "", errors.New("le montant doit être supérieur à zéro")
	}

	const prixBTC = 50000.0

	montantCrypto := montant / prixBTC

	// Arrondi à trois chiffres après la virgule,
	// conformément à l'indice donné dans le PDF.
	montantCrypto = math.Round(montantCrypto*1000) / 1000

	if c.Solde < montantCrypto {
		return "", fmt.Errorf(
			"solde crypto insuffisant : solde %.3f %s, montant demandé %.3f %s",
			c.Solde,
			c.Monnaie,
			montantCrypto,
			c.Monnaie,
		)
	}

	c.Solde -= montantCrypto

	message := fmt.Sprintf(
		"Paiement de %.2f€ converti en %.3f %s depuis l'adresse %s",
		montant,
		montantCrypto,
		c.Monnaie,
		c.Adresse,
	)

	return message, nil
}

// ProcesserPanier calcule le total des articles
// puis utilise le moyen de paiement fourni.
func ProcesserPanier(payeur Payeur, articles []float64) {
	var total float64

	for _, prix := range articles {
		total += prix
	}

	fmt.Printf("\nTotal du panier : %.2f€\n", total)

	// Type switch pour identifier le moyen de paiement.
	switch p := payeur.(type) {
	case *CarteCredit:
		fmt.Printf("Mode utilisé : Carte bancaire de %s\n", p.Titulaire)

	case *PayPal:
		fmt.Printf("Mode utilisé : PayPal avec le compte %s\n", p.Email)

	case *Crypto:
		fmt.Printf("Mode utilisé : Crypto %s\n", p.Monnaie)

	default:
		fmt.Println("Mode utilisé : moyen de paiement inconnu")
	}

	message, err := payeur.Payer(total)

	if err != nil {
		fmt.Println("Paiement refusé :", err)
		return
	}

	fmt.Println("Paiement accepté :", message)
}

// Vérification à la compilation que les structures
// satisfont bien l'interface Payeur.
var _ Payeur = &CarteCredit{}
var _ Payeur = &PayPal{}
var _ Payeur = &Crypto{}

func main() {
	articles := []float64{25.50, 14.99, 9.50}

	carte := &CarteCredit{
		Numero:    "4970123412345678",
		Titulaire: "Youssef Myje",
		Solde:     150.00,
	}

	paypal := &PayPal{
		Email: "youssef@example.com",
		Solde: 100.00,
	}

	crypto := &Crypto{
		Adresse: "bc1q-exemple-adresse-wallet",
		Solde:   0.010,
		Monnaie: "BTC",
	}

	fmt.Println("=== Test du paiement par carte bancaire ===")
	ProcesserPanier(carte, articles)
	fmt.Printf("Nouveau solde de la carte : %.2f€\n", carte.Solde)

	fmt.Println("\n=== Test du paiement par PayPal ===")
	ProcesserPanier(paypal, articles)
	fmt.Printf("Nouveau solde PayPal : %.2f€\n", paypal.Solde)

	fmt.Println("\n=== Test du paiement par cryptomonnaie ===")
	ProcesserPanier(crypto, articles)
	fmt.Printf(
		"Nouveau solde crypto : %.3f %s\n",
		crypto.Solde,
		crypto.Monnaie,
	)
}
