package doctrine

import (
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	namespaceSeparator = string(rune(token.CharBackslash))
	nsORMNeedle        = `Doctrine\ORM\Mapping`
	nsODMNeedle        = `Doctrine\ODM\MongoDB\Mapping`
	nsORM              = nsORMNeedle + namespaceSeparator
	nsODM              = nsODMNeedle + `\Annotations\`

	markerEntity           = `Entity`
	markerMappedSuperclass = `MappedSuperclass`
	markerDocument         = `Document`

	ormEntity           = nsORM + markerEntity
	ormMappedSuperclass = nsORM + markerMappedSuperclass
	ormColumn           = nsORM + `Column`
	ormManyToOne        = nsORM + `ManyToOne`
	ormOneToOne         = nsORM + `OneToOne`
	ormOneToMany        = nsORM + `OneToMany`
	ormManyToMany       = nsORM + `ManyToMany`
	odmDocument         = nsODM + markerDocument
	odmMappedSuperclass = nsODM + markerMappedSuperclass
	odmField            = nsODM + `Field`
	odmID               = nsODM + `Id`
	odmReferenceOne     = nsODM + `ReferenceOne`
	odmEmbedOne         = nsODM + `EmbedOne`
	odmReferenceMany    = nsODM + `ReferenceMany`
	odmEmbedMany        = nsODM + `EmbedMany`

	classObjectManager      = `Doctrine\Persistence\ObjectManager`
	classManagerRegistry    = `Doctrine\Persistence\ManagerRegistry`
	classObjectRepository   = `Doctrine\Persistence\ObjectRepository`
	classEntityManager      = `Doctrine\ORM\EntityManagerInterface`
	classEntityRepository   = `Doctrine\ORM\EntityRepository`
	classQueryBuilder       = `Doctrine\ORM\QueryBuilder`
	classAbstractQuery      = `Doctrine\ORM\AbstractQuery`
	classQuery              = `Doctrine\ORM\Query`
	classDocumentRepository = `Doctrine\ODM\MongoDB\Repository\DocumentRepository`
	classDateTime           = `DateTime`
	classDateTimeImmutable  = `DateTimeImmutable`
	classDateInterval       = `DateInterval`

	argRepositoryClass = "repositoryClass"
	argType            = "type"
	argNullable        = "nullable"
	argEnumType        = "enumType"
)

type roleKind uint8

const (
	roleEntity roleKind = iota
	roleSuperclass
	roleColumn
	roleID
	roleToOne
	roleToMany
)

type role struct {
	kind    roleKind
	manager manager
}

var roles = lowerKeys(map[string]role{
	ormEntity: {roleEntity, orm}, ormMappedSuperclass: {roleSuperclass, orm}, ormColumn: {roleColumn, orm},
	ormManyToOne: {roleToOne, orm}, ormOneToOne: {roleToOne, orm},
	ormOneToMany: {roleToMany, orm}, ormManyToMany: {roleToMany, orm},
	odmDocument: {roleEntity, odm}, odmMappedSuperclass: {roleSuperclass, odm}, odmField: {roleColumn, odm}, odmID: {roleID, odm},
	odmReferenceOne: {roleToOne, odm}, odmEmbedOne: {roleToOne, odm},
	odmReferenceMany: {roleToMany, odm}, odmEmbedMany: {roleToMany, odm},
})

var repositoryBases = [...]string{orm: classEntityRepository, odm: classDocumentRepository}

func lowerKeys[V any](m map[string]V) map[string]V {
	out := make(map[string]V, len(m))
	for k, v := range m {
		out[strings.ToLower(k)] = v
	}
	return out
}
