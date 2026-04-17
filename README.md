# 🐠 Piscine Golang

## 📚 Catégories d'exercices

### 🔤 Chaînes de Caractères

Manipulation et transformation de texte en Go.

- **strlen** - Calculer la longueur d'une chaîne
- **strrev** - Inverser une chaîne de caractères
- **concat** - Concaténer deux chaînes
- **concatparams** - Joindre plusieurs chaînes avec retours à la ligne
- **basicjoin** - Joindre un tableau de chaînes sans séparateur
- **join** - Joindre un tableau de chaînes avec séparateur
- **split** - Diviser une chaîne par un séparateur
- **splitwhitespaces** - Diviser une chaîne par espaces/tabulations
- **index** - Trouver l'index d'une sous-chaîne
- **compare** - Comparer deux chaînes lexicographiquement

### 🔗 Conversion et Analyse de Texte

Convertir entre chaînes et nombres, analyser le texte.

- **atoi** - Convertir chaîne en entier (validation complète)
- **basicatoi** - Conversion basique chaîne vers entier
- **basicatoi2** - Conversion chaîne vers entier (avec validation)
- **trimatoi** - Convertir en entier en passant les espaces/signes
- **printstr** - Imprimer une chaîne caractère par caractère

### 🔤 Classification de Caractères

Vérifier les propriétés des caractères dans une chaîne.

- **isalpha** - Vérifier si la chaîne contient uniquement des alphanumériques
- **isnumeric** - Vérifier si la chaîne contient uniquement des chiffres
- **islower** - Vérifier si la chaîne est entièrement minuscule
- **isupper** - Vérifier si la chaîne est entièrement majuscule
- **isprintable** - Vérifier si les caractères sont imprimables (ASCII 32-126)
- **alphacount** - Compter les caractères alphabétiques dans une chaîne

### 🔄 Transformation de Casse

Convertir entre majuscules, minuscules et casse mixte.

- **toupper** - Convertir au MAJUSCULES
- **tolower** - Convertir en minuscules
- **capitalize** - Mettre en majuscule les mots (après caractères non-alphanumériques)

### 📍 Accès aux Caractères

Récupérer des caractères spécifiques d'une chaîne.

- **firstrune** - Obtenir le premier caractère (rune)
- **lastrune** - Obtenir le dernier caractère (rune)
- **nrune** - Obtenir le nième caractère (rune)

### 🔢 Mathématiques

Opérations mathématiques et calculs numériques.

- **sqrt** - Calculer la racine carrée entière
- **isnegative** - Vérifier si un nombre est négatif
- **recursivefactorial** - Calculer la factorielle (récursif)
- **iterativefactorial** - Calculer la factorielle (itératif)
- **recursivepower** - Calculer une puissance (récursif)
- **iterativepower** - Calculer une puissance (itératif)
- **isprime** - Vérifier si un nombre est premier
- **findnextprime** - Trouver le prochain nombre premier
- **fibonacci** - Calculer la suite de Fibonacci

### 👉 Pointeurs et Références

Manipuler des pointeurs et gérer les références en Go.

- **swap** - Échanger deux entiers via pointeurs
- **pointone** - Définir la valeur d'un pointeur à 1
- **ultimatepointone** - Définir un triple pointeur à 1
- **divmod** - Diviser et modulo deux nombres (résultats via pointeurs)
- **ultimatedivmod** - Division/modulo avec modification de pointeurs

### 📏 Tableaux et Slices

Opérations sur les tableaux et slices Go.

- **appendrange** - Créer un tableau à partir d'une plage [min, max]
- **makerange** - Créer un tableau pré-alloué à partir d'une plage
- **map** - Appliquer une fonction à chaque élément, retourner un tableau booléen
- **foreach** - Exécuter une fonction sur chaque élément
- **countif** - Compter les éléments correspondant à un prédicat
- **any** - Vérifier si au moins un élément correspond au prédicat
- **issorted** - Vérifier si un tableau est trié selon un comparateur
- **printwordstables** - Afficher chaque chaîne sur une nouvelle ligne

### 🖨️ Affichage et Impression

Fonctions d'affichage et de formatage.

- **printnbr** - Imprimer un entier (récursivement)
- **printnbrinorder** - Imprimer les chiffres d'un nombre en ordre croissant
- **printcomb** - Imprimer toutes les combinaisons 3 chiffres (000-789)
- **printcomb2** - Imprimer tous les couples de nombres 2 chiffres (00-99)

### 🏛️ Concepts Fondamentaux

Programmes autonomes démontrant les concepts de base de Go.

- **main/main** - Programme principal avec fonction Atoi
- **boolean/main** - Déterminer si le programme a un nombre pair ou impair d'arguments
- **point/main** - Démonstrer l'utilisation de structs avec pointeurs
- **printalphabet/main** - Afficher l'alphabet minuscule
- **printdigits/main** - Afficher les chiffres 0-9
- **printreversealphabet/main** - Afficher l'alphabet inversé (z-a)
- **printprogramname/main** - Extraire et afficher le nom du programme
- **printparams/main** - Afficher chaque argument en ligne de commande
- **revparams/main** - Afficher les arguments en ordre inverse

---

## 🎯 Progression d'Apprentissage

1. **Débutant** : Chaînes de caractères simples, conversion texte/nombres
2. **Élémentaire** : Classification de caractères, transformation de casse
3. **Intermédiaire** : Mathématiques, algorithmes, pointeurs
4. **Avancé** : Tableaux, slices, fonctions d'ordre supérieur, concepts génériques

---

## 📖 Concepts Couverts

- ✅ Types primitifs et conversions
- ✅ Chaînes et runes (Unicode)
- ✅ Pointeurs et références
- ✅ Tableaux et slices
- ✅ Fonctions de première classe et callbacks
- ✅ Récursion vs itération
- ✅ Algorithmes classiques (tri, recherche, prime, etc.)
- ✅ Manipulation d'arguments en ligne de commande
- ✅ Structs et composition
