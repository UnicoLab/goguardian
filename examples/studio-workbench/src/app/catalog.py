from domain.price import book_price


def catalog_price(cents, copies):
    # TODO(price) Decide how to round a discounted order.
    return book_price(cents, copies)
