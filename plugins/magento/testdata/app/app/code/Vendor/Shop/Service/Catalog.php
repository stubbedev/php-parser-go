<?php

namespace Vendor\Shop\Service;

use Magento\Catalog\Api\Data\ProductExtensionFactory;
use Magento\Catalog\Api\Data\ProductInterface;
use Magento\Catalog\Api\Data\ProductSearchResultsInterfaceFactory;
use Magento\Catalog\Api\ProductRepositoryInterface;
use Magento\Catalog\Model\Product;
use Magento\Catalog\Model\ProductFactory;
use Magento\Framework\ObjectManagerInterface;
use Vendor\Shop\Model\Thing;
use Vendor\Shop\Model\ThingFactory;

class Catalog
{
    public function __construct(
        private ProductFactory $productFactory,
        private Product\Proxy $lazyProduct,
        private ProductExtensionFactory $extensionFactory,
        private ProductSearchResultsInterfaceFactory $resultsFactory,
        private ThingFactory $thingFactory,
        private Thing\Interceptor $intercepted,
        private ObjectManagerInterface $objectManager,
        private ProductRepositoryInterface $repository,
        private \Vendor\Shop\Model\Plain\Proxy $plainProxy,
    ) {
    }

    public function products(): void
    {
        $product = $this->productFactory->create();
        $sku = $product->getSku();
        $lazy = $this->lazyProduct->getFinalPrice();
        $extension = $product->getExtensionAttributes();
        $stock = $extension?->getStockItem();
        $tags = $extension?->getTags();
        $qty = $stock?->getQty();
        $code = $stock?->getExtensionAttributes()?->getWarehouseCode();
        $created = $this->extensionFactory->create();
        $featured = $created->setIsFeatured(true);
        $created->setStockItem('none');
        $missing = $created->getColour();
        $results = $this->resultsFactory->create();
        $items = $results->getItems();
        $fromRepository = $this->repository->get('sku')->getExtensionAttributes();
        $plain = $this->plainProxy;
    }

    public function objectManager(): void
    {
        $product = $this->objectManager->get(ProductInterface::class);
        $thing = $this->objectManager->create(Thing::class);
        $repository = $this->objectManager->get(ProductRepositoryInterface::class);
        $self = $this->objectManager->get(ObjectManagerInterface::class);
        $dynamic = $this->objectManager->get('Vendor\Shop\Model\Thing');
        $static = \Magento\Framework\App\ObjectManager::getInstance()->get(Thing::class);
        $test = (new \Magento\Framework\TestFramework\Unit\Helper\ObjectManager())->getObject(Thing::class);
    }

    public function magic(): void
    {
        $thing = $this->thingFactory->create();
        $color = $thing->getColor();
        $set = $thing->setColor('red');
        $chained = $thing->setColor('red')->setSize(2)->getLabel();
        $has = $thing->hasColor();
        $unset = $thing->unsColor();
        $wrong = $thing->setColor('a', 'b');
        $interceptedLabel = $this->intercepted->getLabel();
        $productMagic = $this->productFactory->create()->setName('x');
        $getter = $thing->get();
        $plain = (new \Vendor\Shop\Model\Plain())->setColor('x');
    }
}
