package i18n

const (
	RootShort Key = "root.short"

	LangShort   Key = "lang.short"
	LangCurrent Key = "lang.current"
	LangSet     Key = "lang.set"

	ListShort         Key = "list.short"
	ListEmpty         Key = "list.empty"
	ListNameLabel     Key = "list.name_label"
	ListHostLabel     Key = "list.host_label"
	ListTagsLabel     Key = "list.tags_label"
	ListDefaultMarker Key = "list.default_marker"

	StatusShort         Key = "status.short"
	StatusIdentityLabel Key = "status.identity_label"
	StatusRepoHeading   Key = "status.repo_heading"
	StatusPathLabel     Key = "status.path_label"
	StatusMatch         Key = "status.match"
	StatusMismatch      Key = "status.mismatch"

	UseShort      Key = "use.short"
	UseFlagGlobal Key = "use.flag_global"
	UseGlobalSet  Key = "use.global_set"
	UseRepoSet    Key = "use.repo_set"

	NewShort             Key = "new.short"
	NewPromptName        Key = "new.prompt_name"
	NewPromptEmail       Key = "new.prompt_email"
	NewPromptProvider    Key = "new.prompt_provider"
	NewPromptHost        Key = "new.prompt_host"
	NewPromptPassphrase  Key = "new.prompt_passphrase"
	NewKeychainStoreFail Key = "new.keychain_store_fail"
	NewKeychainStored    Key = "new.keychain_stored"
	NewCreated           Key = "new.created"
	NewPubkeyHeading     Key = "new.pubkey_heading"
	NewFlagName          Key = "new.flag_name"
	NewFlagEmail         Key = "new.flag_email"
	NewFlagProvider      Key = "new.flag_provider"
	NewFlagHost          Key = "new.flag_host"
	NewFlagHostAlias     Key = "new.flag_host_alias"
	NewFlagTags          Key = "new.flag_tags"
	NewFlagPassphrase    Key = "new.flag_passphrase"

	EditShort     Key = "edit.short"
	EditUpdated   Key = "edit.updated"
	EditFlagName  Key = "edit.flag_name"
	EditFlagEmail Key = "edit.flag_email"
	EditFlagTags  Key = "edit.flag_tags"

	DeleteShort      Key = "delete.short"
	DeleteErrDefault Key = "delete.err_default"
	DeleteConfirm    Key = "delete.confirm"
	DeleteCancelled  Key = "delete.cancelled"
	DeleteDeleted    Key = "delete.deleted"
	DeleteFlagYes    Key = "delete.flag_yes"

	CheckShort        Key = "check.short"
	CheckNoProfiles   Key = "check.no_profiles"
	CheckKeyMissing   Key = "check.key_missing"
	CheckKeychainNote Key = "check.keychain_note"
	CheckKeyPresent   Key = "check.key_present"
	CheckResolves     Key = "check.resolves"
	CheckMismatch     Key = "check.mismatch"
	CheckErrUnhealthy Key = "check.err_unhealthy"

	CloneShort           Key = "clone.short"
	CloneCloning         Key = "clone.cloning"
	CloneCloned          Key = "clone.cloned"
	CloneIdentityApplied Key = "clone.identity_applied"
	CloneErrNoMatch      Key = "clone.err_no_match"
	CloneErrMultiMatch   Key = "clone.err_multi_match"
	CloneFlagProfile     Key = "clone.flag_profile"

	TUITitle            Key = "tui.title"
	TUIResolvedSuffix   Key = "tui.resolved_suffix"
	TUIDefaultSuffix    Key = "tui.default_suffix"
	TUIHelpLine         Key = "tui.help_line"
	TUIFormNewTitle     Key = "tui.form_new_title"
	TUIFormEditTitle    Key = "tui.form_edit_title"
	TUIFormFooter       Key = "tui.form_footer"
	TUIFieldID          Key = "tui.field_id"
	TUIFieldName        Key = "tui.field_name"
	TUIFieldEmail       Key = "tui.field_email"
	TUIFieldProvider    Key = "tui.field_provider"
	TUIFieldHost        Key = "tui.field_host"
	TUIFieldHostAlias   Key = "tui.field_host_alias"
	TUIFieldTags        Key = "tui.field_tags"
	TUIConfirmDelete    Key = "tui.confirm_delete"
	TUIShowKeyContinue  Key = "tui.showkey_continue"
	TUIShowKeyCreated   Key = "tui.showkey_created"
	TUIStatusDefaultSet Key = "tui.status_default_set"
	TUIStatusUpdated    Key = "tui.status_updated"
	TUIStatusDeleted    Key = "tui.status_deleted"
	TUIStatusCreated    Key = "tui.status_created"
	TUIStatusProtected  Key = "tui.status_protected"

	GuardShort         Key = "guard.short"
	GuardOnShort       Key = "guard.on_short"
	GuardOffShort      Key = "guard.off_short"
	GuardVerifyShort   Key = "guard.verify_short"
	GuardIsOn          Key = "guard.is_on"
	GuardIsOff         Key = "guard.is_off"
	GuardTurnedOff     Key = "guard.turned_off"
	GuardRefused       Key = "guard.refused"
	GuardErrShared     Key = "guard.err_shared"
	GuardErrForeign    Key = "guard.err_foreign"
	ErrNotRepo         Key = "err.not_repo"
	SigningOn          Key = "signing.on"
	SigningRegister    Key = "signing.register"
	FlagSign           Key = "flag.sign"
	AgentLoadFail      Key = "agent.load_fail"
	EditReapply        Key = "edit.reapply"
	EditOutdated       Key = "edit.outdated"
	EditConfirm        Key = "edit.confirm"
	EditReapplied      Key = "edit.reapplied"
	EditFlagYes        Key = "edit.flag_yes"
	RepoNotRemembered  Key = "repo.not_remembered"
	StatusGuardLabel   Key = "status.guard_label"
	StatusSigningLabel Key = "status.signing_label"
	On                 Key = "on"
	Off                Key = "off"
	CheckSigning       Key = "check.signing"
	TUISigned          Key = "tui.signed"
	TUIStatusSignOn    Key = "tui.status_sign_on"
	TUIStatusSignOff   Key = "tui.status_sign_off"
	TUIConfirmReapply  Key = "tui.confirm_reapply"
	TUIStatusReapplied Key = "tui.status_reapplied"
)

var catalog = map[Lang]map[Key]string{
	EN: {
		RootShort: "Manage multiple Git/SSH identities without losing track of which one is active",

		LangShort:   "Show or set the interface language (en/fr)",
		LangCurrent: "current language: %s",
		LangSet:     "language set to %s",

		ListShort:         "List all profiles",
		ListEmpty:         "No profiles yet. Run 'gident new <id>' to create one.",
		ListNameLabel:     "name:",
		ListHostLabel:     "host:",
		ListTagsLabel:     "tags:",
		ListDefaultMarker: " (default)",

		StatusShort:         "Show which profile resolves here and why",
		StatusIdentityLabel: "identity:",
		StatusRepoHeading:   "Repository:",
		StatusPathLabel:     "path:",
		StatusMatch:         "local config matches",
		StatusMismatch:      "local config does not match (found %s <%s>)",

		UseShort:      "Apply a profile to this repo, or set the global default with --global",
		UseFlagGlobal: "set the global default profile instead of a repo override",
		UseGlobalSet:  "global default set: %s <%s>",
		UseRepoSet:    "repo now uses %s: %s <%s>",

		NewShort:             "Create a profile and generate its SSH key",
		NewPromptName:        "Display name (for commits): ",
		NewPromptEmail:       "Email: ",
		NewPromptProvider:    "Provider (github/gitlab/other): ",
		NewPromptHost:        "Host (e.g. github.com): ",
		NewPromptPassphrase:  "SSH key passphrase (leave empty for none): ",
		NewKeychainStoreFail: "could not store passphrase in system keychain: %s",
		NewKeychainStored:    "passphrase stored in system keychain",
		NewCreated:           "profile %s created",
		NewPubkeyHeading:     "Public key (add it to %s):",
		NewFlagName:          "display name for commits",
		NewFlagEmail:         "email for commits and the SSH key",
		NewFlagProvider:      "github, gitlab, or other",
		NewFlagHost:          "SSH host (defaults based on provider)",
		NewFlagHostAlias:     "SSH config Host alias (defaults to <id> with _ replaced by -)",
		NewFlagTags:          "tags for filtering",
		NewFlagPassphrase:    "prompt for an SSH key passphrase",

		EditShort:     "Edit a profile's name, email or tags",
		EditUpdated:   "profile %s updated",
		EditFlagName:  "new display name",
		EditFlagEmail: "new email",
		EditFlagTags:  "new tags (replaces existing)",

		DeleteShort:      "Delete a profile and its SSH key",
		DeleteErrDefault: "%q is the global default profile; set another default first with 'gident use <other> --global'",
		DeleteConfirm:    "Delete profile %q and its SSH key? [y/N] ",
		DeleteCancelled:  "cancelled",
		DeleteDeleted:    "profile %s deleted",
		DeleteFlagYes:    "skip confirmation",

		CheckShort:        "Validate profile and SSH configuration health",
		CheckNoProfiles:   "no profiles yet",
		CheckKeyMissing:   "%s: SSH key missing at %s",
		CheckKeychainNote: " (passphrase in keychain)",
		CheckKeyPresent:   "%s: SSH key present%s",
		CheckResolves:     "resolves to %s (%s)",
		CheckMismatch:     "local git config does not match resolved profile",
		CheckErrUnhealthy: "health check found issues",

		CloneShort:           "Clone a repo using a resolved profile's SSH identity",
		CloneCloning:         "cloning with profile %s",
		CloneCloned:          "cloned to %s",
		CloneIdentityApplied: "identity applied: %s <%s>",
		CloneErrNoMatch:      "no profile matches host %q and no global default is set; pass --profile",
		CloneErrMultiMatch:   "multiple profiles match host %q; pass --profile to disambiguate",
		CloneFlagProfile:     "profile id to use (skips auto-detection from the URL host)",

		TUITitle:            "gident: profiles",
		TUIResolvedSuffix:   "  ← resolved here",
		TUIDefaultSuffix:    "  (default)",
		TUIHelpLine:         "n: new · e: edit · d: delete · g: set default · s: signing · l: language · q: quit",
		TUIFormNewTitle:     "New profile",
		TUIFormEditTitle:    "Edit %s",
		TUIFormFooter:       "tab/shift+tab: move field · enter on last field: submit · esc: cancel",
		TUIFieldID:          "id (e.g. github_personal)",
		TUIFieldName:        "name",
		TUIFieldEmail:       "email",
		TUIFieldProvider:    "provider (github/gitlab/other)",
		TUIFieldHost:        "host (e.g. github.com)",
		TUIFieldHostAlias:   "host alias (ssh config Host)",
		TUIFieldTags:        "tags (comma-separated)",
		TUIConfirmDelete:    "Delete profile %q and its SSH key? [y/N]",
		TUIShowKeyContinue:  "press any key to continue",
		TUIShowKeyCreated:   "Profile %q created.\n\nPublic key (add it to %s):\n\n%s",
		TUIStatusDefaultSet: "global default set: %s",
		TUIStatusUpdated:    "profile %s updated",
		TUIStatusDeleted:    "profile %s deleted",
		TUIStatusCreated:    "profile created",
		TUIStatusProtected:  "%q is the global default; set another default first",

		GuardShort:         "Refuse commits made under the wrong identity in this repo",
		GuardOnShort:       "Turn the guard on in this repo",
		GuardOffShort:      "Turn the guard off in this repo",
		GuardVerifyShort:   "Fail if the commit identity does not match (used by the hook)",
		GuardIsOn:          "guard on: commits under another identity are refused",
		GuardIsOff:         "guard off; run 'gident guard on' to enable it",
		GuardTurnedOff:     "guard turned off in this repo",
		GuardRefused:       "commit refused: wrong identity\n  profile:  %s (%s)\n  expected: %s <%s>\n  found:    %s <%s>\n  fix:      gident use %s",
		GuardErrShared:     "hooks are managed elsewhere in this repo (Husky, core.hooksPath); add 'gident guard verify' to your pre-commit hook to enable the guard",
		GuardErrForeign:    "the existing pre-commit hook is not a shell script; call 'gident guard verify' from it to enable the guard",
		ErrNotRepo:         "not inside a git repository",
		SigningOn:          "commits and tags are signed with the key of this profile",
		SigningRegister:    "GitHub: add the public key a second time with the type \"Signing Key\", otherwise commits show as Unverified",
		FlagSign:           "sign commits and tags with the SSH key of this profile",
		AgentLoadFail:      "could not load the key into ssh-agent: %s",
		EditReapply:        "a repo not listed here? Run 'gident use %s' in it",
		EditOutdated:       "these repos still use the previous settings:",
		EditConfirm:        "Update them now? [y/N] ",
		EditReapplied:      "repos updated",
		EditFlagYes:        "update the repos that use this profile without asking",
		RepoNotRemembered:  "this repo will not be offered for updates: %s",
		TUIConfirmReapply:  "These repos still use the previous settings of %s:\n\n%s\n\nUpdate them now? [y/N]",
		TUIStatusReapplied: "profile %s and its repos updated",
		StatusGuardLabel:   "guard:",
		StatusSigningLabel: "signing:",
		On:                 "on",
		Off:                "off",
		CheckSigning:       "signing does not match the profile here; run 'gident use %s'",
		TUISigned:          "signed",
		TUIStatusSignOn:    "signing on for %s",
		TUIStatusSignOff:   "signing off for %s",
	},
	FR: {
		RootShort: "Gère plusieurs identités Git/SSH sans jamais perdre le fil de celle qui est active",

		LangShort:   "Affiche ou change la langue de l'interface (en/fr)",
		LangCurrent: "langue actuelle : %s",
		LangSet:     "langue changée : %s",

		ListShort:         "Liste tous les profils",
		ListEmpty:         "Aucun profil pour l'instant. Lance 'gident new <id>' pour en créer un.",
		ListNameLabel:     "nom :",
		ListHostLabel:     "hôte :",
		ListTagsLabel:     "tags :",
		ListDefaultMarker: " (défaut)",

		StatusShort:         "Montre quel profil s'applique ici et pourquoi",
		StatusIdentityLabel: "identité :",
		StatusRepoHeading:   "Dépôt :",
		StatusPathLabel:     "chemin :",
		StatusMatch:         "la config locale correspond",
		StatusMismatch:      "la config locale ne correspond pas (trouvé %s <%s>)",

		UseShort:      "Applique un profil à ce dépôt, ou définit le défaut global avec --global",
		UseFlagGlobal: "définit le profil par défaut global au lieu d'un override de dépôt",
		UseGlobalSet:  "défaut global défini : %s <%s>",
		UseRepoSet:    "ce dépôt utilise désormais %s : %s <%s>",

		NewShort:             "Crée un profil et génère sa clé SSH",
		NewPromptName:        "Nom affiché (pour les commits) : ",
		NewPromptEmail:       "Email : ",
		NewPromptProvider:    "Fournisseur (github/gitlab/autre) : ",
		NewPromptHost:        "Hôte (ex. github.com) : ",
		NewPromptPassphrase:  "Passphrase de la clé SSH (vide = aucune) : ",
		NewKeychainStoreFail: "impossible de stocker la passphrase dans le trousseau système : %s",
		NewKeychainStored:    "passphrase stockée dans le trousseau système",
		NewCreated:           "profil %s créé",
		NewPubkeyHeading:     "Clé publique (à ajouter sur %s) :",
		NewFlagName:          "nom affiché pour les commits",
		NewFlagEmail:         "email pour les commits et la clé SSH",
		NewFlagProvider:      "github, gitlab, ou autre",
		NewFlagHost:          "hôte SSH (déduit du fournisseur par défaut)",
		NewFlagHostAlias:     "alias Host dans la config SSH (par défaut <id> avec _ remplacé par -)",
		NewFlagTags:          "tags pour filtrer",
		NewFlagPassphrase:    "demande une passphrase pour la clé SSH",

		EditShort:     "Modifie le nom, l'email ou les tags d'un profil",
		EditUpdated:   "profil %s mis à jour",
		EditFlagName:  "nouveau nom affiché",
		EditFlagEmail: "nouvel email",
		EditFlagTags:  "nouveaux tags (remplace les existants)",

		DeleteShort:      "Supprime un profil et sa clé SSH",
		DeleteErrDefault: "%q est le profil par défaut global ; définis un autre défaut d'abord avec 'gident use <autre> --global'",
		DeleteConfirm:    "Supprimer le profil %q et sa clé SSH ? [o/N] ",
		DeleteCancelled:  "annulé",
		DeleteDeleted:    "profil %s supprimé",
		DeleteFlagYes:    "ignore la confirmation",

		CheckShort:        "Valide la santé des profils et de la configuration SSH",
		CheckNoProfiles:   "aucun profil pour l'instant",
		CheckKeyMissing:   "%s : clé SSH manquante à %s",
		CheckKeychainNote: " (passphrase dans le trousseau)",
		CheckKeyPresent:   "%s : clé SSH présente%s",
		CheckResolves:     "résout vers %s (%s)",
		CheckMismatch:     "la config git locale ne correspond pas au profil résolu",
		CheckErrUnhealthy: "des problèmes ont été détectés",

		CloneShort:           "Clone un dépôt en utilisant l'identité SSH d'un profil résolu",
		CloneCloning:         "clonage avec le profil %s",
		CloneCloned:          "cloné dans %s",
		CloneIdentityApplied: "identité appliquée : %s <%s>",
		CloneErrNoMatch:      "aucun profil ne correspond à l'hôte %q et aucun défaut global n'est défini ; utilise --profile",
		CloneErrMultiMatch:   "plusieurs profils correspondent à l'hôte %q ; utilise --profile pour lever l'ambiguïté",
		CloneFlagProfile:     "id du profil à utiliser (court-circuite la détection automatique depuis l'URL)",

		TUITitle:            "gident : profils",
		TUIResolvedSuffix:   "  ← résolu ici",
		TUIDefaultSuffix:    "  (défaut)",
		TUIHelpLine:         "n : nouveau · e : éditer · d : supprimer · g : définir défaut · s : signature · l : langue · q : quitter",
		TUIFormNewTitle:     "Nouveau profil",
		TUIFormEditTitle:    "Édition %s",
		TUIFormFooter:       "tab/shift+tab : changer de champ · entrée sur le dernier champ : valider · esc : annuler",
		TUIFieldID:          "id (ex. github_personal)",
		TUIFieldName:        "nom",
		TUIFieldEmail:       "email",
		TUIFieldProvider:    "fournisseur (github/gitlab/autre)",
		TUIFieldHost:        "hôte (ex. github.com)",
		TUIFieldHostAlias:   "alias Host (config SSH)",
		TUIFieldTags:        "tags (séparés par des virgules)",
		TUIConfirmDelete:    "Supprimer le profil %q et sa clé SSH ? [o/N]",
		TUIShowKeyContinue:  "appuie sur une touche pour continuer",
		TUIShowKeyCreated:   "Profil %q créé.\n\nClé publique (à ajouter sur %s) :\n\n%s",
		TUIStatusDefaultSet: "défaut global défini : %s",
		TUIStatusUpdated:    "profil %s mis à jour",
		TUIStatusDeleted:    "profil %s supprimé",
		TUIStatusCreated:    "profil créé",
		TUIStatusProtected:  "%q est le profil par défaut global ; définis un autre défaut d'abord",

		GuardShort:         "Refuse les commits faits sous la mauvaise identité dans ce dépôt",
		GuardOnShort:       "Active le garde-fou dans ce dépôt",
		GuardOffShort:      "Désactive le garde-fou dans ce dépôt",
		GuardVerifyShort:   "Échoue si l'identité du commit ne correspond pas (utilisé par le hook)",
		GuardIsOn:          "garde-fou actif : les commits sous une autre identité sont refusés",
		GuardIsOff:         "garde-fou inactif ; lance 'gident guard on' pour l'activer",
		GuardTurnedOff:     "garde-fou désactivé dans ce dépôt",
		GuardRefused:       "commit refusé : mauvaise identité\n  profil :  %s (%s)\n  attendu : %s <%s>\n  trouvé :  %s <%s>\n  corriger : gident use %s",
		GuardErrShared:     "les hooks sont gérés ailleurs dans ce dépôt (Husky, core.hooksPath) ; ajoute 'gident guard verify' à ton hook pre-commit pour activer le garde-fou",
		GuardErrForeign:    "le hook pre-commit existant n'est pas un script shell ; appelle 'gident guard verify' dedans pour activer le garde-fou",
		ErrNotRepo:         "pas dans un dépôt git",
		SigningOn:          "commits et tags signés avec la clé de ce profil",
		SigningRegister:    "GitHub : ajoute la clé publique une deuxième fois avec le type « Signing Key », sinon les commits s'affichent « Unverified »",
		FlagSign:           "signe les commits et les tags avec la clé SSH de ce profil",
		AgentLoadFail:      "impossible de charger la clé dans ssh-agent : %s",
		EditReapply:        "un dépôt manque ? Lance 'gident use %s' dedans",
		EditOutdated:       "ces dépôts utilisent encore les anciens réglages :",
		EditConfirm:        "Les mettre à jour maintenant ? [o/N] ",
		EditReapplied:      "dépôts mis à jour",
		EditFlagYes:        "met à jour les dépôts qui utilisent ce profil sans demander",
		RepoNotRemembered:  "les mises à jour ne seront pas proposées pour ce dépôt : %s",
		TUIConfirmReapply:  "Ces dépôts utilisent encore les anciens réglages de %s :\n\n%s\n\nLes mettre à jour maintenant ? [o/N]",
		TUIStatusReapplied: "profil %s et ses dépôts mis à jour",
		StatusGuardLabel:   "garde-fou actif :",
		StatusSigningLabel: "commits signés :",
		On:                 "oui",
		Off:                "non",
		CheckSigning:       "la signature ne correspond pas au profil ici ; lance 'gident use %s'",
		TUISigned:          "signé",
		TUIStatusSignOn:    "signature activée pour %s",
		TUIStatusSignOff:   "signature désactivée pour %s",
	},
}
