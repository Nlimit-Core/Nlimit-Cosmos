# 🤝 Guide de Contribution

## Avant de Commencer

1. **Fork** le dépôt
2. **Clone** votre fork : `git clone https://github.com/your-username/Nlimit-Cosmos.git`
3. **Créez une branche** : `git checkout -b feature/your-feature-name`

## Processus de Contribution

### 1. Choisir une Phase
- **Phase 1** (Cosmos Hub) : Modules Go, gouvernance, staking
- **Phase 2** (Solana VM) : Programs Rust, DEX, bridge
- **Phase 3** (Avalanche) : Subnets, VMs, Teleporter

### 2. Développement

```bash
# Install dependencies
go mod download

# Make changes
# ...

# Run tests
make test

# Format code
make fmt

# Lint
make lint
```

### 3. Tests

- [ ] Écrire des tests unitaires
- [ ] Écrire des tests d'intégration
- [ ] Vérifier la couverture (>80%)
- [ ] Tester sur Testnet

### 4. Commit et Push

```bash
# Commit messages format
# feat: Add feature description
# fix: Fix bug description
# docs: Update documentation
# test: Add tests
# refactor: Refactor code

git commit -m "feat: Add new feature"
git push origin feature/your-feature-name
```

### 5. Pull Request

- [ ] Remplir le template PR
- [ ] Référencer les issues pertinentes
- [ ] Passer les tests CI/CD
- [ ] Demander des reviews

## Directives de Code

### Go
- Suivre [Effective Go](https://golang.org/doc/effective_go)
- Utiliser `gofmt` pour le formatage
- Ajouter des commentaires pour les fonctions publiques

### Rust
- Suivre [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
- Utiliser `rustfmt` et `clippy`
- Tester avec `cargo test`

## Standards de Qualité

- ✅ Tests > 80% coverage
- ✅ Documentation complète
- ✅ Linter sans erreurs
- ✅ Performance benchmarks
- ✅ Pas de warnings

## Communication

- **Issues** : Bugs, features, questions
- **Discussions** : Conversations générales
- **PR Reviews** : Retours sur les changements

## Récompenses

Les contributors actifs seront récompensés avec :
- Crédits de visibilité
- Tokens du système
- Droits de gouvernance

## Besoin d'Aide ?

- 📖 Lire la [documentation](docs/)
- 💬 Ouvrir une [discussion](https://github.com/Nlimit-Core/Nlimit-Cosmos/discussions)
- 🐛 Signaler un [bug](https://github.com/Nlimit-Core/Nlimit-Cosmos/issues)

Merci de contribuer ! 🙏
