# Système de paiement en Go

Exercice réalisé dans le cadre du cours sur les interfaces et le système de types en Go.

## Fonctionnalités

Le programme permet de traiter un panier avec plusieurs moyens de paiement :

- carte bancaire ;
- PayPal ;
- cryptomonnaie.

Chaque moyen de paiement implémente implicitement l'interface `Payeur`.

## Lancer le projet

```bash
go run paiement.go