package symfony

const (
	classPsrContainer       = `Psr\Container\ContainerInterface`
	classContainer          = `Symfony\Component\DependencyInjection\ContainerInterface`
	classParameterBag       = `Symfony\Component\DependencyInjection\ParameterBag\ParameterBagInterface`
	classContainerBag       = `Symfony\Component\DependencyInjection\ParameterBag\ContainerBagInterface`
	classAbstractController = `Symfony\Bundle\FrameworkBundle\Controller\AbstractController`
	classRequest            = `Symfony\Component\HttpFoundation\Request`
	classInputBag           = `Symfony\Component\HttpFoundation\InputBag`
	classHeaderBag          = `Symfony\Component\HttpFoundation\HeaderBag`
	classInput              = `Symfony\Component\Console\Input\InputInterface`
	classInputArgument      = `Symfony\Component\Console\Input\InputArgument`
	classInputOption        = `Symfony\Component\Console\Input\InputOption`
	classCommand            = `Symfony\Component\Console\Command\Command`
	classApplication        = `Symfony\Component\Console\Application`
	classArgument           = `Symfony\Component\Console\Attribute\Argument`
	classOption             = `Symfony\Component\Console\Attribute\Option`
	classForm               = `Symfony\Component\Form\FormInterface`
	classFormFactory        = `Symfony\Component\Form\FormFactoryInterface`
	classFormBuilder        = `Symfony\Component\Form\FormBuilderInterface`
	classHandleTrait        = `Symfony\Component\Messenger\HandleTrait`
	classEnvelope           = `Symfony\Component\Messenger\Envelope`
	classStamp              = `Symfony\Component\Messenger\Stamp\StampInterface`
	classAsMessageHandler   = `Symfony\Component\Messenger\Attribute\AsMessageHandler`
	classEventDispatcher    = `Psr\EventDispatcher\EventDispatcherInterface`
	classSerializer         = `Symfony\Component\Serializer\SerializerInterface`
	classDenormalizer       = `Symfony\Component\Serializer\Normalizer\DenormalizerInterface`
	classCache              = `Symfony\Contracts\Cache\CacheInterface`
)
