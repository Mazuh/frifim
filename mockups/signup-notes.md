# Signup and account planning

## Initial product scope

Frifim is a voluntary organizer for adults in a shared household. The initial hosted beta is invitation-only, with public registration disabled. A self-hosted installation can have a separate first-account bootstrap or registration setting. The prototype simulates signup, login and household setup without sending or storing credentials.

## Proposed account data

| Data | Purpose |
| --- | --- |
| Account ID | Stable internal identity. |
| Email | Unique login and recovery address, with an explicit normalization policy and a verification timestamp. |
| Display name | Human-readable name in shared household views. A nickname is sufficient and need not be unique. |
| Password hash | Salted, adaptive password hash (for example, Argon2id). The password and its confirmation are transient inputs. |
| Language preference | Optional supported locale (`en-US`, `pt-BR`, `es-ES`) or system language. Resolve the request's language when no explicit preference exists. |
| Theme preference | System, light or dark. |
| Created/updated timestamps | Account lifecycle and administration. |

A household, its memberships, and invitations are separate records. An invitation can identify its target household and intended email, store a hash of a random token, and have expiry, revocation and redemption timestamps. The user's most recently opened household is a preference, subject to current membership. Existing invitations should be usable even when public account creation is closed, if allowed by the deployment's registration mode.

For an adult-only beta, a simple adult eligibility declaration is a product access condition. If retained, record the declaration and its timestamp without requesting a birth date. Record the version and acceptance time of any beta terms that the eventual deployment actually uses. Privacy information and any legally required consent need to be handled according to their respective purposes.

Use a verified email, secure account recovery, protected sessions and rate-limited authentication for the implemented application. NIST's current password guidance recommends at least 15 characters for password-only authentication, support for long passphrases and password managers, and avoiding arbitrary composition rules. [NIST SP 800-63B-4](https://pages.nist.gov/800-63-4/sp800-63b.html), [OWASP password storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html), [OWASP email verification](https://cheatsheetseries.owasp.org/cheatsheets/Email_Validation_and_Verification_Cheat_Sheet.html)

## Privacy and age requirements to consider before hosting

The reviewed rules do not prescribe a universal registration form for an ordinary, private, adult household organizer. Email, a display name and credentials are a proportionate starting point for the planned features. Full legal name, date of birth, phone number, street address, national identity documents, payment details and gender have no current product purpose.

- **EU and Spain.** GDPR requires purpose limitation, data minimization, a lawful basis and transparent information when personal data is collected. The Spanish data protection law has specific rules for minors' consent, including parental authorization when consent is used for children under 14. For this adult-only beta, avoid collecting dates of birth merely because the service operates in Spain. Before real signup, provide a privacy notice explaining the controller, data, purposes, legal bases, retention and rights, and establish a way for people to exercise those rights. [European Commission GDPR principles](https://commission.europa.eu/law/law-topic/data-protection/information-business-and-organisations/principles-gdpr_en), [GDPR obligations](https://commission.europa.eu/law/law-topic/data-protection/information-business-and-organisations/obligations_en), [Spanish Organic Law 3/2018, Article 7](https://boe.es/diario_boe/txt.php?id=BOE-A-2018-16673)
- **United States.** COPPA applies to covered child-directed online services and general-audience operators with actual knowledge that they are collecting information from children under 13. The FTC says general-audience services are not required by COPPA to investigate users' ages. State privacy and child-protection laws vary by location and service scope. California's CCPA, for example, has applicability thresholds and collection-notice requirements for covered businesses. Review applicability if the hosted service grows or admits children. [FTC COPPA guidance](https://www.ftc.gov/business-guidance/resources/childrens-online-privacy-protection-rule-not-just-kids-sites), [California Privacy Protection Agency FAQ](https://cppa.ca.gov/faq)
- **Brazil.** LGPD Articles 6 and 9 call for collecting only necessary data and informing people about its purposes, processing and rights. Brazil's Digital ECA also covers services targeted at or likely to be accessed by children and teenagers, depending on actual service characteristics, ease of access and risk. The ANPD's December 2026 age-assurance guidance distinguishes age assurance from identity verification. It prohibits relying solely on self-declaration for access to products or services unsuitable or prohibited for minors. The initial private adult invitation policy is relevant to scope, but the eventual product and its accessibility still require assessment. Verify applicability and any required age-assurance approach before a Brazilian public launch. [LGPD](https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2018/lei/l13709compilado.htm), [ANPD Digital ECA scope guidance](https://www.gov.br/anpd/pt-br/assuntos/noticias/anpd-publica-guia-que-esclarece-quem-deve-cumprir-e-quais-sao-as-responsabilidades-das-plataformas-na-protecao-de-criancas-e-adolescentes), [ANPD age-assurance guidance](https://www.gov.br/anpd/pt-br/assuntos/noticias/anpd-publica-guia-sobre-mecanismos-de-afericao-de-idade-e-estende-prazo-para-plataformas-se-adaptarem-a-implantacao-dessas-solucoes)

The applicable obligations depend on the operator, audience, territories served and processing, as well as hosting arrangements. The future public or cloud deployment should review its actual scope, international data transfers, privacy notice and registration policy. These notes are product-planning research, not a launch compliance determination. A beta acknowledgment should explain the software's experimental status rather than try to waive statutory rights or the operator's responsibilities.
